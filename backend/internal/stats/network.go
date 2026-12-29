package stats

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/shirou/gopsutil/v4/net"
)

type Network struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"` // "ethernet" or "wifi"
	Active bool     `json:"active"`
	IPv4   []string `json:"ipv4"`
	IPv6   []string `json:"ipv6"`
	SSID   string   `json:"ssid,omitempty"`
}

func GetNetwork() ([]Network, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	networks := []Network{}
	for _, i := range ifaces {
		t := ifaceType(i.Name)
		if t == "virtual" { // lo, docker0, veth...
			continue
		}

		n := Network{
			Name:   i.Name,
			Type:   t,
			Active: isActive(i.Name),
			IPv4:   []string{},
			IPv6:   []string{},
		}

		for _, a := range i.Addrs {
			ip, _, _ := strings.Cut(a.Addr, "/") // drop "/20"
			if strings.Contains(ip, ":") {
				n.IPv6 = append(n.IPv6, ip)
			} else {
				n.IPv4 = append(n.IPv4, ip)
			}
		}

		if t == "wifi" && n.Active {
			n.SSID = wifiSSID(i.Name)
		}
		networks = append(networks, n)
	}

	fmt.Println(networks)
	return networks, nil
}

func counters() (map[string]net.IOCountersStat, error) {
	list, err := net.IOCounters(true)
	if err != nil {
		return nil, err
	}
	m := map[string]net.IOCountersStat{}
	for _, c := range list {
		m[c.Name] = c
	}
	return m, nil
}

// Linux describes each interface as files under /sys/class/net/<name>/
func ifaceType(name string) string {
	if exists("/sys/class/net/" + name + "/wireless") {
		return "wifi"
	}
	if exists("/sys/class/net/" + name + "/device") {
		return "ethernet"
	}
	return "virtual"
}

func isActive(name string) bool {
	b, err := os.ReadFile("/sys/class/net/" + name + "/operstate")
	return err == nil && strings.TrimSpace(string(b)) == "up"
}

func wifiSSID(name string) string {
	out, err := exec.Command("iw", "dev", name, "link").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if s, ok := strings.CutPrefix(strings.TrimSpace(line), "SSID: "); ok {
			return s
		}
	}
	return ""
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func mbps(before, after uint64, secs float64) float64 {
	if after < before {
		return 0
	}
	return round2(float64(after-before) * 8 / secs / 1_000_000)
}
