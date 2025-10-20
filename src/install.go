// DZM
package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v2"
)

func createNewConfig(newConfigPath string) (err error) {
	_, err = os.Stat(newConfigPath)
	if err == nil {
		err = fmt.Errorf("configuration file already exists at %s: refusing to overwrite", newConfigPath)
		return
	}

	var newConfig ExtConfig

	const defaultDNSAddress string = "localhost"
	const defaultDNSPort string = "53"

	userResponse, err := promptUser("Please enter the address of the DNS server [default: %s]: ", defaultDNSAddress)
	if err != nil {
		err = fmt.Errorf("unable to prompt for new DNS server address")
		return
	}

	if userResponse != "" {
		newConfig.TargetDNSServerAddress = strings.TrimSpace(userResponse)
	} else {
		newConfig.TargetDNSServerAddress = defaultDNSAddress
	}

	userResponse, err = promptUser("Please enter the port of the DNS server [default: %s]: ", defaultDNSPort)
	if err != nil {
		err = fmt.Errorf("unable to prompt for new DNS server address")
		return
	}

	if userResponse != "" {
		newConfig.TargetDNSServerPort = strings.TrimSpace(userResponse)
	} else {
		newConfig.TargetDNSServerPort = defaultDNSPort
	}

	_, err = parseEndpointAddress(newConfig.TargetDNSServerAddress, newConfig.TargetDNSServerPort)
	if err != nil {
		err = fmt.Errorf("invalid DNS address: %v", err)
		return
	}

	userResponse, err = promptUser("Please enter the file path to your update key (leave empty if no key is required): ")
	if err != nil {
		err = fmt.Errorf("unable to prompt for new DNS server address")
		return
	}
	if userResponse != "" {
		newConfig.DNSUpdateKeyFilePath = strings.TrimSpace(userResponse)
	}

	configBytes, err := yaml.Marshal(newConfig)
	if err != nil {
		err = fmt.Errorf("invalid configuration syntax: %v", err)
		return
	}

	err = os.WriteFile(newConfigPath, configBytes, 0600)
	if err != nil {
		err = fmt.Errorf("failed to write new config: %v", err)
		return
	}

	printMessage(verbosityStandard, "Successfully wrote new configuration file to %s\n", newConfigPath)
	return
}
