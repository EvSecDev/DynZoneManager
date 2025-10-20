// DZM
package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

func parseExternalConfig(extConfigPath string, overrides Overrides) (parsedConfig Config, err error) {
	if extConfigPath == "" {
		err = fmt.Errorf("config file path cannot be empty")
		return
	}

	extConfigFile, err := os.ReadFile(extConfigPath)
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

	parsedConfig.net.serverSocket, err = parseEndpointAddress(extConfig.TargetDNSServerAddress, extConfig.TargetDNSServerPort)
	if err != nil {
		err = fmt.Errorf("invalid DNS server address: %v", err)
		return
	}

	// Record parsing
	for _, zone := range extConfig.DNSZones {
		skip := checkForOverride(overrides.zoneName, zone.Name)
		if skip {
			printMessage(verbosityProgress, "zone %s not desired, skipping.\n", zone.Name)
			continue
		}

		zone.Name, err = normalizeFQDN(zone.Name)
		if err != nil {
			err = fmt.Errorf("invalid zone name: %v", err)
			return
		}

		var parsedZoneConfig Zones
		parsedZoneConfig.name = zone.Name

		for _, localRecord := range zone.Records {
			skip = checkForOverride(overrides.recordName, localRecord.Name)
			if skip {
				printMessage(verbosityProgress, "record %s not desired, skipping.\n", localRecord.Name)
				continue
			}
			skip = checkForOverride(overrides.recordType, localRecord.Type)
			if skip {
				printMessage(verbosityProgress, "record type %s not desired, skipping.\n", localRecord.Type)
				continue
			}
			skip = checkForOverride(overrides.recordTTL, fmt.Sprintf("%v", localRecord.TTL))
			if skip {
				printMessage(verbosityProgress, "record data '%s' not desired, skipping.\n", localRecord.TTL)
				continue
			}

			localRecord.Name, err = normalizeFQDN(localRecord.Name)
			if err != nil {
				err = fmt.Errorf("invalid record name: %v", err)
				return
			}

			var parsedRecord RecordInfo

			parsedRecord.name = localRecord.Name
			parsedRecord.dnstype = localRecord.Type
			parsedRecord.ttl = localRecord.TTL

			for _, recordData := range localRecord.Data {
				skip = checkForOverride(overrides.recordData, recordData)
				if skip {
					printMessage(verbosityProgress, "record data '%s' not desired, skipping.\n", recordData)
					continue
				}

				parsedRecord.data = append(parsedRecord.data, recordData)
			}

			parsedZoneConfig.records = append(parsedZoneConfig.records, parsedRecord)
		}

		parsedConfig.zones = append(parsedConfig.zones, parsedZoneConfig)
	}

	// Key parsing
	if extConfig.DNSUpdateKeyFilePath != "" {
		var keyFile []byte
		keyFile, err = os.ReadFile(extConfig.DNSUpdateKeyFilePath)
		if err != nil {
			err = fmt.Errorf("failed to read key file: %v", err)
			return
		}

		parsedConfig.tsig, err = parseTSIGFile(string(keyFile))
		if err != nil {
			err = fmt.Errorf("invalid TSIG key '%s': %v", extConfig.DNSUpdateKeyFilePath, err)
			return
		}

		parsedConfig.tsig.name, err = normalizeFQDN(parsedConfig.tsig.name)
		if err != nil {
			err = fmt.Errorf("invalid TSIG key name: %v", err)
		}
	}

	return
}
