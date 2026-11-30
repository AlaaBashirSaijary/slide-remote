package pairing

import (
	"net"
	"regexp"
	"testing"
)

func TestNewTokenLengthAndUnique(t *testing.T) {
	a, b := NewToken(), NewToken()
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(a) || a == b {
		t.Fatalf("bad tokens %q %q", a, b)
	}
}

func TestPairURI(t *testing.T) {
	got := PairURI(net.ParseIP("192.168.43.1"), 8765, "tok")
	if got != "slideremote://192.168.43.1:8765?t=tok" {
		t.Fatal(got)
	}
}

func ips(s ...string) []net.IP {
	var r []net.IP
	for _, x := range s {
		r = append(r, net.ParseIP(x))
	}
	return r
}

func TestPickIPv4PrefersPrivate(t *testing.T) {
	got, err := PickIPv4(ips("127.0.0.1", "169.254.1.1", "172.16.0.5", "10.0.0.7", "192.168.43.1", "8.8.8.8", "fe80::1"))
	if err != nil || got.String() != "192.168.43.1" {
		t.Fatalf("got %v %v", got, err)
	}
	got, _ = PickIPv4(ips("172.16.0.5", "10.0.0.7"))
	if got.String() != "10.0.0.7" {
		t.Fatalf("got %v", got)
	}
	got, _ = PickIPv4(ips("172.20.1.1"))
	if got.String() != "172.20.1.1" {
		t.Fatalf("got %v", got)
	}
}

func TestPickIPv4OnlyLinkLocalErrors(t *testing.T) {
	if _, err := PickIPv4(ips("169.254.3.3", "127.0.0.1")); err == nil {
		t.Fatal("expected error")
	}
}

func TestPickIPv4EmptyErrors(t *testing.T) {
	if _, err := PickIPv4(nil); err == nil {
		t.Fatal("expected error")
	}
}
