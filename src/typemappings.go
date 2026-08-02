package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/miekg/dns"
)

// Converts specific DNS types into generic strings to match against local config
func getRecordTypeText(recordType uint16, record dns.RR) (recordData string, recordTTL uint32, err error) {
	recordTTL = record.Header().Ttl

	switch recordType {
	case dns.TypeA:
		// IPv4 address
		if r, ok := record.(*dns.A); ok {
			recordData = r.A.String()
		} else {
			err = fmt.Errorf("record type assertion failed for A record")
			return
		}
	case dns.TypeAAAA:
		// IPv6 address
		if r, ok := record.(*dns.AAAA); ok {
			recordData = r.AAAA.String()
		} else {
			err = fmt.Errorf("record type assertion failed for AAAA record")
			return
		}
	case dns.TypeCNAME:
		// Canonical Name
		if r, ok := record.(*dns.CNAME); ok {
			recordData = r.Target
		} else {
			err = fmt.Errorf("record type assertion failed for CNAME record")
			return
		}
	case dns.TypeMX:
		// Mail Exchange
		if r, ok := record.(*dns.MX); ok {
			recordData = fmt.Sprintf("%d %s", r.Preference, r.Mx)
		} else {
			err = fmt.Errorf("record type assertion failed for MX record")
			return
		}
	case dns.TypeNS:
		// Name Server
		if r, ok := record.(*dns.NS); ok {
			recordData = r.Ns
		} else {
			err = fmt.Errorf("record type assertion failed for NS record")
			return
		}
	case dns.TypePTR:
		// Pointer
		if r, ok := record.(*dns.PTR); ok {
			recordData = r.Ptr
		} else {
			err = fmt.Errorf("record type assertion failed for PTR record")
			return
		}
	case dns.TypeSOA:
		// Start of Authority
		if r, ok := record.(*dns.SOA); ok {
			recordData = fmt.Sprintf("%s %s %d %d %d %d", r.Ns, r.Mbox, r.Serial, r.Refresh, r.Retry, r.Expire)
		} else {
			err = fmt.Errorf("record type assertion failed for SOA record")
			return
		}
	case dns.TypeTXT:
		// Text
		if r, ok := record.(*dns.TXT); ok {
			recordData = fmt.Sprintf("%s", r.Txt)
		} else {
			err = fmt.Errorf("record type assertion failed for TXT record")
			return
		}
	case dns.TypeSRV:
		// Service locator
		if r, ok := record.(*dns.SRV); ok {
			recordData = fmt.Sprintf("%d %d %d %s", r.Priority, r.Weight, r.Port, r.Target)
		} else {
			err = fmt.Errorf("record type assertion failed for SRV record")
			return
		}
	case dns.TypeCAA:
		// Certification Authority Authorization
		if r, ok := record.(*dns.CAA); ok {
			recordData = fmt.Sprintf("%d %s %s", r.Flag, r.Tag, r.Value)
		} else {
			err = fmt.Errorf("record type assertion failed for CAA record")
			return
		}
	case dns.TypeTLSA:
		// TLS Authentication
		if r, ok := record.(*dns.TLSA); ok {
			recordData = fmt.Sprintf("%d %d %d %s", r.Usage, r.Selector, r.MatchingType, r.Certificate)
		} else {
			err = fmt.Errorf("record type assertion failed for TLSA record")
			return
		}
	case dns.TypeHTTPS:
		// HTTPS record
		if r, ok := record.(*dns.HTTPS); ok {
			recordData = fmt.Sprintf("%d %s %s", r.Priority, r.Target, r.Value)
		} else {
			err = fmt.Errorf("record type assertion failed for HTTPS record")
			return
		}
	default:
		err = fmt.Errorf("Unknown record type")
	}
	return
}

// Converts DNS record value strings into specific DNS resource records
func getRecordTextType(recordName string, recordType string, recordTTL uint32, recordData string) (rrSet dns.RR, err error) {
	switch dns.StringToType[recordType] {
	case dns.TypeA:
		rrSet = &dns.A{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeA,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			A: net.ParseIP(recordData),
		}
		if rrSet.(*dns.A).A == nil {
			err = fmt.Errorf("invalid IP address: %s", recordData)
			return
		}
	case dns.TypeAAAA:
		rrSet = &dns.AAAA{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeAAAA,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			AAAA: net.ParseIP(recordData),
		}
		if rrSet.(*dns.AAAA) == nil {
			err = fmt.Errorf("invalid IP address: %s", recordData)
			return
		}
	case dns.TypeCNAME:
		rrSet = &dns.CNAME{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeCNAME,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Target: recordData,
		}
	case dns.TypeMX:
		parts := strings.Fields(recordData)
		if len(parts) < 2 {
			err = fmt.Errorf("invalid MX record format")
			return
		}

		priority := 0
		fmt.Sscanf(parts[0], "%d", &priority)
		rrSet = &dns.MX{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeMX,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Mx:         parts[1],
			Preference: uint16(priority),
		}
	case dns.TypeNS:
		rrSet = &dns.NS{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeNS,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Ns: recordData,
		}
	case dns.TypePTR:
		rrSet = &dns.PTR{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypePTR,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Ptr: recordData,
		}
	case dns.TypeSOA:
		rrSet = &dns.SOA{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeSOA,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Ns: recordData,
		}
	case dns.TypeTXT:
		rrSet = &dns.TXT{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeTXT,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Txt: []string{recordData},
		}
	case dns.TypeSRV:
		rrSet = &dns.SRV{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeSRV,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Target: recordData,
		}
	case dns.TypeCAA:
		parts := strings.Fields(recordData)
		if len(parts) < 3 {
			err = fmt.Errorf("invalid CAA record format")
			return
		}
		var flag int
		flag, err = strconv.Atoi(parts[0])
		if err != nil {
			err = fmt.Errorf("invalid numeric in CAA flag field: %v", err)
			return
		}

		rrSet = &dns.CAA{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeCAA,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Flag:  uint8(flag),
			Tag:   parts[1],
			Value: parts[2],
		}
	case dns.TypeTLSA:
		parts := strings.Fields(recordData)
		if len(parts) < 4 {
			err = fmt.Errorf("invalid TLSA record format")
			return
		}
		var usage, selector, matchType int
		usage, err = strconv.Atoi(parts[0])
		if err != nil {
			err = fmt.Errorf("invalid numeric in TLSA field: %v", err)
			return
		}
		selector, err = strconv.Atoi(parts[1])
		if err != nil {
			err = fmt.Errorf("invalid numeric in TLSA field: %v", err)
			return
		}
		matchType, err = strconv.Atoi(parts[2])
		if err != nil {
			err = fmt.Errorf("invalid numeric in TLSA field: %v", err)
			return
		}

		rrSet = &dns.TLSA{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(recordName),
				Rrtype: dns.TypeTLSA,
				Ttl:    recordTTL,
				Class:  dns.ClassINET,
			},
			Usage:        uint8(usage),
			Selector:     uint8(selector),
			MatchingType: uint8(matchType),
			Certificate:  parts[3],
		}
	case dns.TypeHTTPS:
		parts := strings.Fields(recordData)
		if len(parts) < 2 {
			err = fmt.Errorf("invalid HTTPS record format")
			return
		}

		var priority int
		priority, err = strconv.Atoi(parts[0])
		if err != nil {
			err = fmt.Errorf("invalid priority in HTTPS record: %v", err)
			return
		}

		target := parts[1]
		svcValue := make([]dns.SVCBKeyValue, 0)

		for i := 2; i < len(parts); i++ {
			kv := strings.SplitN(parts[i], "=", 2)
			if len(kv) != 2 {
				continue
			}
			if kv[0] == "alpn" && kv[1] != "" {
				alpn := new(dns.SVCBAlpn)
				alpn.Alpn = strings.Split(kv[1], ",")
				svcValue = append(svcValue, alpn)
			}
		}

		lset := &dns.HTTPS{}
		lset.Hdr = dns.RR_Header{
			Name:   dns.Fqdn(recordName),
			Rrtype: dns.TypeHTTPS,
			Ttl:    recordTTL,
			Class:  dns.ClassINET,
		}
		lset.Priority = uint16(priority)
		lset.Target = target
		lset.Value = svcValue

		rrSet = lset
	default:
		err = fmt.Errorf("Unknown record type")
	}
	return
}
