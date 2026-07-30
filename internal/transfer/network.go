package transfer

import (
	"fmt"
	"net"

	"github.com/0xMoonrise/gato/internal/config"
)

var localIP string

func ConfigIP(cfg *config.Config) error {
	ip, err := getInterfaceIP(cfg.Interface.Name)

	if err != nil {
		return fmt.Errorf("interface %s: %w", cfg.Interface.Name, err)
	}

	localIP = ip
	return nil
}

func IP() string {
	return localIP
}

func getInterfaceIP(name string) (string, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return "", fmt.Errorf("interface not found: %w", err)
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return "", fmt.Errorf("cannot get addresses: %w", err)
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}

	return "", fmt.Errorf("no IPv4 address found for %s", name)
}
