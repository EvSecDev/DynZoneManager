package main

// External configuration
type ExtConfig struct {
	TargetDNSServerAddress string       `yaml:"ServerAddress"`
	TargetDNSServerPort    string       `yaml:"ServerPort"`
	DNSUpdateKeyFilePath   string       `yaml:"KeyFilePath,omitempty"`
	DNSZones               []ZoneConfig `yaml:"Zones"`
}

type ZoneConfig struct {
	Name    string         `yaml:"Name"`
	Records []RecordConfig `yaml:"Records"`
}

type RecordConfig struct {
	Name string   `yaml:"Name"`
	Type string   `yaml:"Type"`
	TTL  uint32   `yaml:"TTL"`
	Data []string `yaml:"Data"`
}

// Internal configuration
type Config struct {
	net   NetworkInfo
	tsig  TSIGConfig
	zones []Zones
}

type Zones struct {
	name    string
	records []RecordInfo
}

type RecordInfo struct {
	name    string
	dnstype string
	ttl     uint32
	data    []string
}

type NetworkInfo struct {
	serverSocket string
}

type TSIGConfig struct {
	name      string
	algorithm string
	secret    string
}

type Overrides struct {
	zoneName   string
	recordName string
	recordType string
	recordData string
	recordTTL  string
}
