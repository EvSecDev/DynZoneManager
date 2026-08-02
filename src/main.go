package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
)

func main() {
	const progVersion string = "v0.4.3"
	const usage = `
DNS Dynamic Zone Manager (DZM)
  Provides a framework to manage static records that reside in dynamic DNS zones

Options:
    -c, --config <config path>      Path to the configuration file [default: dns-records.yaml]
    -u, --update                    Update DNS entries that differ from config
    -d, --delete                    Delete DNS entries specified
    -s, --save                      Retrieve specified entries and save to config
    -o, --show-diff                 Shows difference between config and existing records
        --zone                      Override zone by name
        --record                    Override record by name
        --type                      Override record by type
        --data                      Override record by data
        --ttl                       Override record by ttl
        --regex                     Allow regular expressions in override arguments [default: false]
        --init-config <file path>   Create a YAML config at the given path
    -T, --dry-run                   Do not perform any mutating actions
    -t, --test-config               Test JSON configuration syntax
    -v, --verbose <0...5>           Increase details and frequency of progress messages [default: 1]
    -h, --help                      Show this help menu
    -V, --version                   Show version and packages
        --versionid                 Show only version number

Report bugs to: dev@evsec.net
DynZoneManager home page: <https://github.com/EvSecDev/DynZoneManager>
General help using GNU software: <https://www.gnu.org/gethelp/>
`
	// Program Argument Variables
	var configFilePath string
	var updateDNS bool
	var deleteDNS bool
	var downloadDNS bool
	var showDNSDiff bool
	var zoneOverride string
	var recordNameOverride string
	var recordTypeOverride string
	var recordDataOverride string
	var recordTTLOverride string
	var newConfigPath string
	var testConfig bool
	var versionInfoRequested bool
	var versionRequested bool

	// Read Program Arguments - allowing both short and long args
	flag.StringVar(&configFilePath, "c", "dns-records.yaml", "")
	flag.StringVar(&configFilePath, "config", "dns-records.yaml", "")
	flag.BoolVar(&updateDNS, "u", false, "")
	flag.BoolVar(&updateDNS, "update", false, "")
	flag.BoolVar(&deleteDNS, "d", false, "")
	flag.BoolVar(&deleteDNS, "delete", false, "")
	flag.BoolVar(&downloadDNS, "s", false, "")
	flag.BoolVar(&downloadDNS, "save", false, "")
	flag.BoolVar(&showDNSDiff, "o", false, "")
	flag.BoolVar(&showDNSDiff, "show-diff", false, "")
	flag.StringVar(&zoneOverride, "zone", "", "")
	flag.StringVar(&recordNameOverride, "record", "", "")
	flag.StringVar(&recordTypeOverride, "type", "", "")
	flag.StringVar(&recordDataOverride, "data", "", "")
	flag.StringVar(&recordTTLOverride, "ttl", "", "")
	flag.BoolVar(&regexEnabled, "regex", false, "")
	flag.StringVar(&newConfigPath, "init-config", "", "")
	flag.BoolVar(&dryRunEnabled, "T", false, "")
	flag.BoolVar(&dryRunEnabled, "dry-run", false, "")
	flag.BoolVar(&testConfig, "t", false, "")
	flag.BoolVar(&testConfig, "test-config", false, "")
	flag.BoolVar(&versionInfoRequested, "V", false, "")
	flag.BoolVar(&versionInfoRequested, "version", false, "")
	flag.BoolVar(&versionRequested, "versionid", false, "")
	flag.IntVar(&globalVerbosityLevel, "v", 1, "")
	flag.IntVar(&globalVerbosityLevel, "verbosity", 1, "")

	flag.Usage = func() { fmt.Printf("Usage: %s [OPTIONS]...%s", os.Args[0], usage) }
	flag.Parse()

	if versionInfoRequested {
		fmt.Printf("DynZoneManager %s\n", progVersion)
		fmt.Printf("Built using %s(%s) for %s on %s\n", runtime.Version(), runtime.Compiler, runtime.GOOS, runtime.GOARCH)
		fmt.Print("License GPLv3+: GNU GPL version 3 or later <https://gnu.org/licenses/gpl.html>\n")
		fmt.Print("Direct Package Imports: runtime strings golang.org/x/term strconv encoding/base64 github.com/miekg/dns flag fmt time net regexp os gopkg.in/yaml.v2\n")
		return
	} else if versionRequested {
		fmt.Println(progVersion)
		return
	}

	var overrides Overrides
	overrides.zoneName = zoneOverride
	overrides.recordName = recordNameOverride
	overrides.recordType = recordTypeOverride
	overrides.recordData = recordDataOverride
	overrides.recordTTL = recordTTLOverride

	config, err := parseExternalConfig(configFilePath, overrides)
	logError("failed to parse config file", err)

	if testConfig {
		printMessage(verbosityStandard, "configuration file %s test is successful\n", configFilePath)
	} else if newConfigPath != "" {
		err = createNewConfig(newConfigPath)
		logError("Failed install", err)
	} else if updateDNS {
		err = updateDNSRecords(config)
		logError("Failed update", err)
	} else if deleteDNS {
		err = deleteDNSRecords(config)
		logError("Failed delete", err)
	} else if showDNSDiff {
		err = findDifferences(config)
		logError("Failed differential", err)
	} else if downloadDNS {
		err = downloadDNSRecords(configFilePath, config, overrides)
		logError("Failed download", err)
	} else {
		printMessage(verbosityStandard, "No arguments specified or incorrect argument combination. Use '-h' or '--help' to guide your way.\n")
	}
}

func logError(errorDescription string, errorMessage error) {
	if errorMessage == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "%s: %v\n", errorDescription, errorMessage)
	os.Exit(1)
}
