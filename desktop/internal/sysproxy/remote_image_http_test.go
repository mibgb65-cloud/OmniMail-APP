package sysproxy

import (
	"net"
	"testing"
)

func TestOrderDialIPsPrefersIPv4BeforeIPv6(t *testing.T) {
	in := []net.IPAddr{
		{IP: net.ParseIP("2606:4700::1")},
		{IP: net.ParseIP("104.18.1.1")},
		{IP: net.ParseIP("2606:4700::2")},
		{IP: net.ParseIP("104.18.1.2")},
	}
	got := orderDialIPs(in)
	if len(got) != 4 {
		t.Fatalf("应保留全部解析 IP: %d", len(got))
	}
	if got[0].IP.String() != "104.18.1.1" || got[1].IP.String() != "104.18.1.2" ||
		got[2].IP.String() != "2606:4700::1" || got[3].IP.String() != "2606:4700::2" {
		t.Fatalf("IPv4 应优先于 IPv6 且保持相对顺序: %+v", got)
	}
}
