package trustedproxies

import (
	"log"
	"net/netip"
	"strings"
)

func IsTrustedProxy(remoteAddrStr string, trustedProxies *[]netip.Prefix) bool {
	if len(*trustedProxies) == 0 {
		return true
	}

	remoteAddrPort := netip.MustParseAddrPort(remoteAddrStr)

	for _, proxy := range *trustedProxies {
		if proxy.Contains(remoteAddrPort.Addr()) {
			return true
		}
	}

	return false
}

func ParseTrustedProxies(trustedProxies string) ([]netip.Prefix, error) {
	if trustedProxies == "" {
		return []netip.Prefix{}, nil
	}

	logger := log.Default()

	splitStrings := strings.Split(trustedProxies, ",")
	parsedTrustedProxies := []netip.Prefix{}

	for _, proxyString := range splitStrings {
		proxyString = strings.Trim(strings.Trim(strings.TrimSpace(proxyString), "\""), "'")

		// try parsing as an address first
		addr, err := netip.ParseAddr(proxyString)

		// if that fails, try parsing as a prefix
		if err != nil {
			prefix, err := netip.ParsePrefix(proxyString)

			if err != nil {
				return nil, err
			}
			parsedTrustedProxies = append(parsedTrustedProxies, prefix)
			continue
		}

		// if the parsed entry is a simple address, append it as a prefix with a /32 or /128 netmask, respective of the version
		parsedTrustedProxies = append(parsedTrustedProxies, netip.PrefixFrom(addr, addr.BitLen()))
	}

	logger.Printf("Parsed trusted proxies: %v", parsedTrustedProxies)
	return parsedTrustedProxies, nil
}
