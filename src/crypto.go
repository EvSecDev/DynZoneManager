package main

import (
	"encoding/base64"
	"fmt"
	"regexp"

	"github.com/miekg/dns"
)

func parseTSIGFile(keyConfig string) (tsig TSIGConfig, err error) {
	if keyConfig == "" {
		err = fmt.Errorf("cannot parse empty key config")
		return
	}

	// Patterns for key fields
	const (
		namePattern   string = `key\s*\"([a-zA-Z0-9\-\.]+)\"`
		algoPattern   string = `algorithm\s*(hmac-sha[0-9]+)`
		secretPattern string = `secret\s*\"((?:[A-Za-z0-9+\/]{4})*(?:[A-Za-z0-9+\/]{4}|[A-Za-z0-9+\/]{3}=|[A-Za-z0-9+\/]{2}={2}))\"`
	)

	// Compile regex patterns
	nameRegex := regexp.MustCompile(namePattern)
	algoRegex := regexp.MustCompile(algoPattern)
	secretRegex := regexp.MustCompile(secretPattern)

	// Extract values
	keyName := nameRegex.FindStringSubmatch(keyConfig)
	keyAlgo := algoRegex.FindStringSubmatch(keyConfig)
	keySecret := secretRegex.FindStringSubmatch(keyConfig)

	// Validate values
	if len(keyName) != 2 {
		err = fmt.Errorf("failed to extract key name from '%v'", keyName)
		return
	} else if len(keyAlgo) != 2 {
		err = fmt.Errorf("failed to extract key algorithm from '%v'", keyAlgo)
		return
	} else if len(keySecret) != 2 {
		err = fmt.Errorf("failed to extract key secret from '%v'", keySecret)
		return
	}

	// Check algorithm
	var validAlgo string
	switch keyAlgo[1] {
	case "hmac-sha1":
		validAlgo = dns.HmacSHA1
	case "hmac-sha256":
		validAlgo = dns.HmacSHA256
	case "hmac-sha512":
		validAlgo = dns.HmacSHA512
	default:
		err = fmt.Errorf("unsupported key algorithm '%s', must be sha1,sha256,sha512", keyAlgo[1])
		return
	}

	_, decodeErr := base64.StdEncoding.DecodeString(keySecret[1])
	if decodeErr != nil {
		err = fmt.Errorf("invalid base64-encoded TSIG secret: %v", decodeErr)
		return
	}

	// Set return
	tsig.name = keyName[1]
	tsig.algorithm = validAlgo
	tsig.secret = keySecret[1]
	return
}
