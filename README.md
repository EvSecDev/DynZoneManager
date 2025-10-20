# Dynamic Zone Manager

## Overview

### WARNING: This program is still in active testing. Use at your own risk

Problem: You have a dynamic DNS zone that contains static records but you want to store the zone text file in some centralized and/or version controlled repository

Solution: This program.

This program can be used locally on the DNS server or remotely and supports any DNS server that implements RFC2136 (Dynamic Updates).

Due to the wide range of configurations offered by the DNS protocol and RFC2136, it is inevitable that this program will be missing support for many features.

I have no problem including support for every feature, but due to limited time I have opted (for the time being) to only support records and methods that I personally use.

Submit an issue or email me with what feature that you would like to see and I will make it happen!

### Supported Features

- Record Types
  - A/AAAA
  - TXT
  - CNAME
  - CAA
  - MX
  - NS
  - PTR
  - SOA
  - SRV
  - TLSA
- Security
  - TSIG (Transaction Signature) Keys
- Networking
  - IPv4/IPv6
  - TCP and UDP

### Help Menu

```bash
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
```

## Notes

Warnings:

- Program does not work behind caching/resolver DNS server (This includes transparent NAT redirects to those caching/resolver servers)
- Program makes an effort to never remove records until you explicitly tell it to (Use the `--delete` argument to make those changes)
