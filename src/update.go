// DZM
package main

import (
	"fmt"

	"github.com/miekg/dns"
)

func updateDNSRecords(config Config) (err error) {
	outOfSync, err := recordsToUpdate(config)
	if err != nil {
		err = fmt.Errorf("failed DNS lookup: %v", err)
		return
	}

	if dryRunEnabled {
		printMessage(verbosityStandard, "Dry-run enabled - printing updates that would have occurred\n")
	}

	dnsClient := new(dns.Client)

	for _, zone := range outOfSync {
		if len(zone.records) == 0 {
			printMessage(verbosityStandard, "All tracked records in zone %s are up-to-date on DNS server\n", zone.name)
			continue
		}

		err = updateRecord(dnsClient, config.net.serverSocket, config.tsig, zone.name, zone.records)
		if err != nil {
			err = fmt.Errorf("failed to update records: %v", err)
			return
		}
	}
	return
}

func recordsToUpdate(config Config) (outOfSync []Zones, err error) {
	dnsClient := new(dns.Client)
	for _, zone := range config.zones {
		var outOfSyncZone Zones
		outOfSyncZone.name = zone.name

		for _, recordInfo := range zone.records {
			var outOfSyncRecord RecordInfo

			var response *dns.Msg
			response, err = queryRecord(dnsClient, config.net.serverSocket, config.tsig, recordInfo.name, recordInfo.dnstype)
			if err != nil {
				err = fmt.Errorf("failed query to DNS server: %v", err)
				return
			}

			needsUpdating, _, lerr := diffRecords(response.Answer, recordInfo)
			if lerr != nil {
				err = lerr
				return
			}
			if needsUpdating {
				outOfSyncRecord = recordInfo
				outOfSyncZone.records = append(outOfSyncZone.records, outOfSyncRecord)
			}
		}

		outOfSync = append(outOfSync, outOfSyncZone)
	}

	return
}
