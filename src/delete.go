// DZM
package main

import (
	"fmt"
	"strings"

	"github.com/miekg/dns"
)

func deleteDNSRecords(config Config) (err error) {
	dnsClient := new(dns.Client)

	if dryRunEnabled {
		printMessage(verbosityStandard, "Dry-run enabled - printing deletions that would have occurred\n")
	}

	for _, zone := range config.zones {
		if len(zone.records) > 1 {
			printMessage(verbosityStandard, "More than 1 record is selected for deletion, are you sure you want to do this?\nRecords:\n")
			for _, record := range zone.records {
				printMessage(verbosityStandard, "  %v\n", record)
			}

			var userConfirmation string
			userConfirmation, err = promptUser("Type 'yes' to continue: ")
			if err != nil {
				err = fmt.Errorf("unable to prompt for deletion confirmation")
				return
			}

			if strings.ToLower(userConfirmation) != "yes" {
				printMessage(verbosityStandard, "Exiting without deleting anything.\n")
				return
			}
		}

		err = deleteRecord(dnsClient, config.net.serverSocket, config.tsig, zone.name, zone.records)
		if err != nil {
			err = fmt.Errorf("unable to delete chosen records in zone '%s': %v", zone.name, err)
			return
		}
	}
	return
}
