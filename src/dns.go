// DZM
package main

import (
	"fmt"
	"time"

	"github.com/miekg/dns"
)

func queryRecord(dnsClient *dns.Client, dnsServerSocket string, tsigKey TSIGConfig, recordName string, recordType string) (response *dns.Msg, err error) {
	query := new(dns.Msg)
	query.RecursionDesired = false // Tell server we only want what it knows about directly (authoritative)

	rrTypeCode, validCode := dns.StringToType[recordType]
	if !validCode {
		err = fmt.Errorf("invalid string record type '%s'", recordType)
		return
	}
	query.SetQuestion(dns.Fqdn(recordName), rrTypeCode)

	if recordType == "TXT" {
		query.SetEdns0(4096, false)
	}

	if tsigKey.secret != "" {
		query.SetTsig(tsigKey.name, tsigKey.algorithm, defaultTsigFudge, time.Now().Unix())
		dnsClient.TsigSecret = map[string]string{tsigKey.name: tsigKey.secret}
	}

	response, err = sendDNSMessage(dnsClient, dnsServerSocket, query)
	if err != nil {
		err = fmt.Errorf("exchange error with server: %v", err)
		return
	}

	if !response.Authoritative {
		err = fmt.Errorf("server at address %s is not authoritative, refusing to continue", dnsServerSocket)
		return
	}

	return
}

func updateRecord(dnsClient *dns.Client, dnsServerSocket string, tsigKey TSIGConfig, zoneFQDN string, recordUpdates []RecordInfo) (err error) {
	msg := new(dns.Msg)
	msg.SetUpdate(zoneFQDN)

	// Batch updates
	var removeMessages []dns.RR
	var addMessages []dns.RR
	for _, recordInfo := range recordUpdates {
		for _, recordData := range recordInfo.data {
			var rrSet dns.RR
			rrSet, err = getRecordTextType(recordInfo.name, recordInfo.dnstype, recordInfo.ttl, recordData)
			if err != nil {
				err = fmt.Errorf("failed to convert record text to resource record set: %v", err)
				return
			}

			// Resource record variables are secretly pointers
			removalRRSet := dns.Copy(rrSet)
			removalRRSet.Header().Class = dns.ClassANY
			removalRRSet.Header().Ttl = 0

			removeMessages = append(removeMessages, removalRRSet)
			addMessages = append(addMessages, rrSet)

			if dryRunEnabled {
				printMessage(verbosityStandard, "Zone: '%s' - %s Record: '%s'(%d) - Data: '%s'\n", zoneFQDN, recordInfo.dnstype, recordInfo.name, recordInfo.ttl, recordData)
			}
		}
	}
	msg.RemoveRRset(removeMessages)
	msg.Insert(addMessages)

	if tsigKey.secret != "" {
		msg.SetTsig(tsigKey.name, tsigKey.algorithm, 300, time.Now().Unix())
		dnsClient.TsigSecret = map[string]string{tsigKey.name: tsigKey.secret}
	}

	if dryRunEnabled {
		printMessage(verbosityProgress, "Dry-run enabled, aborting updates\n")
		return
	}

	_, err = sendDNSMessage(dnsClient, dnsServerSocket, msg)
	if err != nil {
		err = fmt.Errorf("failed to update records: %v", err)
		return
	}

	return
}

func deleteRecord(dnsClient *dns.Client, dnsServerSocket string, tsigKey TSIGConfig, zoneFQDN string, recordDeletions []RecordInfo) (err error) {
	msg := new(dns.Msg)
	msg.SetUpdate(zoneFQDN)

	// Batch deletions
	var removeMessages []dns.RR
	for _, recordInfo := range recordDeletions {
		for _, recordData := range recordInfo.data {
			var rrSet dns.RR
			rrSet, err = getRecordTextType(recordInfo.name, recordInfo.dnstype, recordInfo.ttl, recordData)
			if err != nil {
				err = fmt.Errorf("failed to convert record text to resource record set: %v", err)
				return
			}

			removalRRSet := dns.Copy(rrSet)
			removalRRSet.Header().Class = dns.ClassANY
			removalRRSet.Header().Ttl = 0

			removeMessages = append(removeMessages, removalRRSet)

			if dryRunEnabled {
				printMessage(verbosityStandard, "Zone: '%s' - %s Record: '%s'(%d) - Data: '%s'\n", zoneFQDN, recordInfo.dnstype, recordInfo.name, recordInfo.ttl, recordData)
			}
		}
	}
	msg.RemoveRRset(removeMessages)

	if tsigKey.secret != "" {
		msg.SetTsig(tsigKey.name, tsigKey.algorithm, 300, time.Now().Unix())
		dnsClient.TsigSecret = map[string]string{tsigKey.name: tsigKey.secret}
	}

	if dryRunEnabled {
		printMessage(verbosityProgress, "Dry-run enabled, not running deletions\n")
		return
	}

	_, err = sendDNSMessage(dnsClient, dnsServerSocket, msg)
	if err != nil {
		err = fmt.Errorf("failed to delete records: %v", err)
		return
	}

	return

}

func sendDNSMessage(dnsClient *dns.Client, dnsServerSocket string, msg *dns.Msg) (response *dns.Msg, err error) {
	dnsClient.Timeout = dnsTimeout

	response, _, err = dnsClient.Exchange(msg, dnsServerSocket)
	if err != nil {
		err = fmt.Errorf("failed exchange with server: %v", err)
		return
	}

	if response == nil {
		err = fmt.Errorf("server returned no response")
		return
	}

	err = parseDNSRCode(response.Rcode)
	if err != nil {
		err = fmt.Errorf("received fatal response code from server: %v", err)
		return
	}
	return
}
