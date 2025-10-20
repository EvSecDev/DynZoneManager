// DZM
package main

import (
	"fmt"
)

func findDifferences(config Config) (err error) {
	outOfSync, err := recordsToUpdate(config)
	if err != nil {
		err = fmt.Errorf("failed DNS lookup: %v", err)
		return
	}

	for _, zone := range outOfSync {
		if len(zone.records) == 0 {
			printMessage(verbosityStandard, "All tracked records in zone %s are up-to-date on DNS server\n", zone.name)
			continue
		}

		for _, record := range zone.records {
			for _, recordData := range record.data {
				printMessage(verbosityStandard, "Zone: '%s' - '%s' Record: '%s' (%v) - Data '%s'\n", zone.name, record.dnstype, record.name, record.ttl, recordData)
			}
		}
	}
	return
}
