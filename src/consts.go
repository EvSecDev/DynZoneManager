package main

import "time"

const (
	verbosityNone int = iota
	verbosityStandard
	verbosityProgress
	verbosityData
	verbosityFullData
	verbosityDebug

	defaultTsigFudge = 300
	dnsTimeout       = 10 * time.Second
)
