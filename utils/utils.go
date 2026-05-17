package utils

import (
	"net"
)

func IsValidConfigType(t string) bool {
	switch t {
	case "str", "json", "yaml", "toml":
		return true
	default:
		return false
	}
}

func IsInternalIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast()
}
