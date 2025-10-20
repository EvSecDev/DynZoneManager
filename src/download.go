// DZM
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/miekg/dns"
	"gopkg.in/yaml.v2"
)

func downloadDNSRecords(configFilePath string, filteredConfig Config, overrides Overrides) (err error) {
	dnsClient := new(dns.Client)

	if overrides.zoneName == "" {
		err = fmt.Errorf("invalid save parameters: cannot download new records without specific zone name")
		return
	}
	if strings.Contains(overrides.zoneName, ",") {
		err = fmt.Errorf("invalid save parameters: cannot download multiple zones at a time")
		return
	}
	if overrides.recordName == "" {
		err = fmt.Errorf("invalid save parameters: cannot download new records without specific record names")
		return
	}
	if overrides.recordType == "" {
		err = fmt.Errorf("invalid save parameters: cannot download new records without specific record type")
		return
	}
	if strings.Contains(overrides.recordType, ",") {
		err = fmt.Errorf("invalid save parameters: cannot download multiple record types at a time")
		return
	}

	extConfigFile, err := os.ReadFile(configFilePath)
	if err != nil {
		err = fmt.Errorf("failed to read config file: %v", err)
		return
	}

	var extConfig ExtConfig
	err = yaml.Unmarshal(extConfigFile, &extConfig)
	if err != nil {
		err = fmt.Errorf("invalid configuration syntax: %v", err)
		return
	}

	recordNameChoices := strings.SplitSeq(overrides.recordName, ",")
	for recordNameChoice := range recordNameChoices {
		var newRecordEntry RecordConfig
		newRecordEntry.Name = recordNameChoice
		newRecordEntry.Type = overrides.recordType

		var response *dns.Msg
		response, err = queryRecord(dnsClient, filteredConfig.net.serverSocket, filteredConfig.tsig, newRecordEntry.Name, newRecordEntry.Type)
		if err != nil {
			err = fmt.Errorf("failed to query for new record: %v", err)
			return
		}

		if len(response.Answer) == 0 {
			printMessage(verbosityStandard, "%s Record %s does not exist\n", overrides.recordType, recordNameChoice)
			continue
		}

		for _, responseRecord := range response.Answer {
			remoteData, remoteTTL, lerr := getRecordTypeText(dns.StringToType[newRecordEntry.Type], responseRecord)
			if lerr != nil {
				err = fmt.Errorf("failed to parse record '%s': %v", recordNameChoice, lerr)
				return
			}

			newRecordEntry.TTL = remoteTTL
			remoteData = strings.TrimPrefix(remoteData, "[")
			remoteData = strings.TrimSuffix(remoteData, "]")
			newRecordEntry.Data = append(newRecordEntry.Data, remoteData)
		}

		// Check here if record already matches existing (need Name, Type, TTL, and data match to skip)
		if recordExistsInConfig(extConfig, newRecordEntry) {
			printMessage(verbosityProgress, "%s Record '%s' is already present in config\n", newRecordEntry.Type, newRecordEntry.Name)
			continue
		}

		for zoneIndex, zone := range extConfig.DNSZones {
			if zone.Name == overrides.zoneName {
				zone.Records = append(zone.Records, newRecordEntry)
				extConfig.DNSZones[zoneIndex] = zone
			}
		}
	}

	if dryRunEnabled {
		printMessage(verbosityStandard, "Dry-run enabled, not writing new config values\n")
		return
	}

	newConfigYAML, err := yaml.Marshal(extConfig)
	if err != nil {
		err = fmt.Errorf("failed to create new JSON config: %v", err)
		return
	}

	err = os.WriteFile(configFilePath, newConfigYAML, 0600)
	if err != nil {
		err = fmt.Errorf("failed to write new JSON config: %v", err)
		return
	}

	printMessage(verbosityStandard, "Successfully saved new records to config file\n")
	return
}

func recordExistsInConfig(config ExtConfig, recordToSearch RecordConfig) (matchFound bool) {
	for _, zone := range config.DNSZones {
		for _, record := range zone.Records {
			if record.Name != recordToSearch.Name {
				continue
			}
			if record.Type != recordToSearch.Type {
				continue
			}
			if record.TTL != recordToSearch.TTL {
				continue
			}

			for _, recordData := range record.Data {
				for _, searchRecordData := range recordToSearch.Data {
					if recordData == searchRecordData {
						matchFound = true
						return
					}
				}
			}
		}
	}

	return
}
