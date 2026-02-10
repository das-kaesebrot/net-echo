package cfg

import (
	"fmt"
	"net/netip"
	"os"
	"strconv"

	"kaesebrot.eu/projects/net-echo/internal/trustedproxies"
)

type NetEchoConfig struct {
	Host                    string
	Port                    int
	TrustedProxies          []netip.Prefix
	TrustedProxiesString    string
	HeaderClientPort        string
	HeaderHttpVersion       string
	HeaderTransportProtocol string
	HeaderRequestTime       string
}

// Creates a new config object with default values and parses environment variables
func Init() (*NetEchoConfig, error) {
	config := new()
	err := config.parseEnv()

	if err != nil {
		return nil, err
	}

	return config, nil
}

func new() *NetEchoConfig {
	return &NetEchoConfig{
		Host:                    "0.0.0.0",
		Port:                    8000,
		TrustedProxies:          []netip.Prefix{},
		HeaderClientPort:        "X-Client-Port",
		HeaderHttpVersion:       "X-Http-Version",
		HeaderTransportProtocol: "X-Transport-Protocol",
		HeaderRequestTime:       "X-Request-Time",
	}
}

func (config *NetEchoConfig) parseEnv() error {
	const envPrefix = "NET_ECHO"

	value, present := os.LookupEnv(fmt.Sprintf("%s_HOST", envPrefix))
	if present {
		config.Host = value
	}

	value, present = os.LookupEnv(fmt.Sprintf("%s_PORT", envPrefix))
	if present {
		i, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("Error while parsing port value '%s': %v", value, err)
		}

		config.Port = i
	}

	value, present = os.LookupEnv(fmt.Sprintf("%s_HEADER_CLIENT_PORT", envPrefix))
	if present {
		config.HeaderClientPort = value
	}

	value, present = os.LookupEnv(fmt.Sprintf("%s_HEADER_HTTP_VERSION", envPrefix))
	if present {
		config.HeaderHttpVersion = value
	}

	value, present = os.LookupEnv(fmt.Sprintf("%s_HEADER_TRANSPORT_PROTOCOL", envPrefix))
	if present {
		config.HeaderTransportProtocol = value
	}

	value, present = os.LookupEnv(fmt.Sprintf("%s_HEADER_REQUEST_TIME", envPrefix))
	if present {
		config.HeaderRequestTime = value
	}

	value, present = os.LookupEnv(fmt.Sprintf("%s_TRUSTED_PROXIES", envPrefix))
	if present {
		config.TrustedProxiesString = value
	}

	var err error
	config.TrustedProxies, err = trustedproxies.ParseTrustedProxies(config.TrustedProxiesString)

	if err != nil {
		return err
	}

	return nil
}
