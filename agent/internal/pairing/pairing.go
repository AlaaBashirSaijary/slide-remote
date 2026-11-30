// Package pairing builds the token, picks the LAN IP and the QR pair URI.
package pairing

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
)

func NewToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func PairURI(ip net.IP, port int, token string) string {
	return fmt.Sprintf("slideremote://%s:%d?t=%s", ip.String(), port, token)
}

var errNone = errors.New("no usable private IPv4 address found")

// PickIPv4 prefers 192.168/16, then 10/8, then 172.16/12.
func PickIPv4(addrs []net.IP) (net.IP, error) {
	nets := []string{"192.168.0.0/16", "10.0.0.0/8", "172.16.0.0/12"}
	for _, c := range nets {
		_, n, _ := net.ParseCIDR(c)
		for _, ip := range addrs {
			if v4 := ip.To4(); v4 != nil && n.Contains(v4) {
				return v4, nil
			}
		}
	}
	return nil, errNone
}
