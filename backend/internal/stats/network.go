package stats

import (
	"log"

	"github.com/shirou/gopsutil/v4/net"
)

type Network struct {
	IPv4     string `json:"ipv4"`
	IPv6     string `json:"ipv6"`
	WifiName string `json:"wifi"`
}

func GetNetwork() (Network, error) {
	ifaces, err := net.Interfaces()

	if err != nil {
		return Network{}, err
	}

	log.Println(ifaces)
	return Network{}, nil
}
