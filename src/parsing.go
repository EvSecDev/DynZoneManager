// DZM
package main

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/miekg/dns"
)

// Validates endpoint address and port, then combines both strings
func parseEndpointAddress(endpointIP string, Port string) (endpointSocket string, err error) {
	// Verify endpoint Port
	endpointPort, _ := strconv.Atoi(Port)
	if endpointPort <= 0 || endpointPort > 65535 {
		err = fmt.Errorf("endpoint port number '%d' out of range", endpointPort)
		return
	}

	// Verify IP address
	IPCheck := net.ParseIP(endpointIP)
	if IPCheck == nil {
		err = fmt.Errorf("endpoint ip '%s' is not valid", endpointIP)
		return
	}

	// Get endpoint socket by ipv6 or ipv4
	if strings.Contains(endpointIP, ":") {
		endpointSocket = "[" + endpointIP + "]" + ":" + strconv.Itoa(endpointPort)
	} else {
		endpointSocket = endpointIP + ":" + strconv.Itoa(endpointPort)
	}

	return
}

func normalizeFQDN(domain string) (fqdn string, err error) {
	if len(domain) < 2 {
		err = fmt.Errorf("name '%s' too short", domain)
		return
	}

	if !strings.HasSuffix(domain, ".") {
		domain = domain + "."
	}

	if strings.HasPrefix(domain, ".") {
		err = fmt.Errorf("name '%s' cannot start with dot", domain)
		return
	}

	for _, char := range domain[:len(domain)-1] {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '.' || char == '-') {
			err = fmt.Errorf("invalid characters in '%s'", domain)
			return
		}
	}

	fqdn = domain
	return
}

// Checks for user-chosen record fields override with given record field
// Returns immediately if override is empty
func checkForOverride(override string, current string) (skip bool) {
	if override == "" {
		return
	}

	userHostChoices := strings.SplitSeq(override, ",")

	// Check each override specified against current
	for userChoice := range userHostChoices {
		// Only assume override choice is regex if user requested it
		if regexEnabled {
			// Prepare user choice as regex
			userRegex, err := regexp.Compile(userChoice)
			if err != nil {
				// Invalid regex, always skip (but print high verbosity what happened)
				printMessage(verbosityStandard, "WARNING: Invalid regular expression: %v\n", err)
				return
			}

			// Check if user regex matches current item, if so return
			if userRegex.MatchString(current) {
				skip = false
				return
			}
		}

		// Don't skip if current is user choice
		if userChoice == current {
			skip = false
			return
		}
		skip = true
	}

	return
}

// Generates specific error messages for fatal response codes
func parseDNSRCode(rcode int) (err error) {
	switch rcode {
	case 1:
		err = fmt.Errorf("server sent 'invalid format' (FORMERR)")
	case 2:
		err = fmt.Errorf("server sent 'failed to complete request' (SERVFAIL)")
	case 4:
		err = fmt.Errorf("server sent 'function not implemented' (NOTIMP)")
	case 5:
		err = fmt.Errorf("server sent 'refused'")
	case 8:
		err = fmt.Errorf("server sent 'not authoritative for zone' (NOTAUTH)")
	case 9:
		err = fmt.Errorf("server sent 'name not in zone' (NOTZONE)")
	}
	return
}

// Checks for differences in a remote record values and TTL compared against local config values and TTL
func diffRecords(queryAnswers []dns.RR, localRecord RecordInfo) (needsUpdating bool, remoteRecord RecordInfo, err error) {
	printMessage(verbosityProgress, "record '%s (%s)':\n", localRecord.name, localRecord.dnstype)

	// Remote doesn't exist, add entire local
	if len(queryAnswers) == 0 {
		printMessage(verbosityProgress, "  Does not exist, marking for creation\n")
		remoteRecord.data = localRecord.data
		needsUpdating = true
	}

	// Search through response values to see if the local record has an entry for it
	for _, answer := range queryAnswers {
		rrTypeCode, validCode := dns.StringToType[localRecord.dnstype]
		if !validCode {
			err = fmt.Errorf("invalid string record type '%s'", localRecord.dnstype)
			return
		}

		remoteData, remoteTTL, lerr := getRecordTypeText(rrTypeCode, answer)
		if lerr != nil {
			err = fmt.Errorf("failed to parse resource record type into text: %v", lerr)
			return
		}

		// Normalize txt - brackets not used in local config
		remoteData = strings.TrimPrefix(remoteData, "[")
		remoteData = strings.TrimSuffix(remoteData, "]")

		// Compare local record value with the existing record data - update when any data differs
		for _, localData := range localRecord.data {
			if localData == remoteData {
				continue
			}

			needsUpdating = true
		}
		if needsUpdating {
			printMessage(verbosityProgress, "  Data differs, marking for modification\n")
			remoteRecord.ttl = remoteTTL
			remoteRecord.data = localRecord.data
			continue
		}

		// Compare local record TTL with existing record TTL
		if localRecord.ttl != remoteTTL && remoteTTL != 0 {
			printMessage(verbosityProgress, "  TTL differs, marking for modification\n")
			remoteRecord.ttl = localRecord.ttl
			remoteRecord.data = localRecord.data
			needsUpdating = true
			continue
		}

		printMessage(verbosityProgress, "  Remote identical to local\n")
	}

	if needsUpdating {
		if len(remoteRecord.data) == 0 {
			err = fmt.Errorf("fatal error comparing local and remote records")
			return
		}

		remoteRecord.name = localRecord.name
		remoteRecord.dnstype = localRecord.dnstype
	}

	return
}
