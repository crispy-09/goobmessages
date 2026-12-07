package urlsafe

import (
	"net"
	"testing"
)

func TestPublicHTTPS(t *testing.T) {
	bad := []string{
		"http://lh3.googleusercontent.com/abc", "https://192.168.0.2/a", "https://0x7f.0.0.1/", "https://127.1/",
		"https://017.0.0.1/", "https://2130706433/", "https://100.64.0.1/", "https://198.18.0.1/",
		"https://localhost./", "https://foo.localhost/", "https://router.home.arpa/", "https://a..b/",
		"https://1.2.3.256/", "https://0.0.0.0/", "https://[::1]/", "https://user@example.com/",
		"https://example.com:8443/", "https://intranet/", "javascript:alert(1)", "file:///etc/passwd",
		"https://ex%61mple.com/", "https://éxample.com/",
	}
	for _, u := range bad {
		if IsPublicHTTPS(u) {
			t.Errorf("%s should be rejected", u)
		}
	}
	good := []string{"https://lh3.googleusercontent.com/abc", "https://8.8.8.8/", "https://www.example.com./x",
		"https://123.example.com/", "https://example.com:443/"}
	for _, u := range good {
		if !IsPublicHTTPS(u) {
			t.Errorf("%s should be allowed", u)
		}
	}
}

func TestGoogleOwned(t *testing.T) {
	if !IsGoogleOwned("https://lh3.googleusercontent.com/abc") {
		t.Error("googleusercontent should be google-owned")
	}
	for _, u := range []string{"https://evilgoogle.com/abc", "https://google.com.evil.net/", "https://x/google.com"} {
		if IsGoogleOwned(u) {
			t.Errorf("%s is not google-owned", u)
		}
	}
}

func TestOpenableLink(t *testing.T) {
	for _, u := range []string{"https://example.com", "http://example.com/a?b", "mailto:a@b.c", "tel:+15555550100"} {
		if !IsOpenableLink(u) {
			t.Errorf("%s should open", u)
		}
	}
	for _, u := range []string{"javascript:alert(1)", "file:///etc/passwd", "data:text/html,x", "smb://host/share",
		"https://user:pw@example.com", "vbscript:x", "ms-settings:", "https:///nohost"} {
		if IsOpenableLink(u) {
			t.Errorf("%s must not open", u)
		}
	}
}

func TestPublicIP(t *testing.T) {
	cases := map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true, "127.0.0.1": false, "10.1.2.3": false, "192.168.0.1": false,
		"169.254.169.254": false, "::1": false, "::": false, "fe80::1": false, "fd00::1": false, "ff02::1": false,
		"::ffff:127.0.0.1": false, "::ffff:8.8.8.8": true, "64:ff9b::a00:1": false, "2002:c0a8:0101::1": false,
		"100.64.0.1": false,
	}
	for s, want := range cases {
		if got := IsPublicIP(net.ParseIP(s)); got != want {
			t.Errorf("IsPublicIP(%s) = %v, want %v", s, got, want)
		}
	}
}

// IPv6 against the IANA special-purpose registry: only global unicast outside the special ranges is public, and
// the forms that carry an IPv4 address are judged by it.
func TestPublicIPv6Table(t *testing.T) {
	cases := []struct {
		ip   string
		want bool
		why  string
	}{
		{"2606:4700::1111", true, "global unicast"},
		{"2a00:1450:4001:80b::200e", true, "global unicast"},
		{"2620:4f:8000::1", true, "AS112 direct delegation is globally reachable"},
		{"::", false, "unspecified"},
		{"::1", false, "loopback"},
		{"::a00:1", false, "IPv4-compatible (deprecated)"},
		{"::808:808", false, "IPv4-compatible, even with a public v4"},
		{"::ffff:127.0.0.1", false, "mapped loopback"},
		{"::ffff:10.0.0.1", false, "mapped private"},
		{"::ffff:8.8.8.8", true, "mapped public"},
		{"64:ff9b::a00:1", false, "NAT64 embedding 10.0.0.1"},
		{"64:ff9b::c0a8:101", false, "NAT64 embedding 192.168.1.1"},
		{"64:ff9b::7f00:1", false, "NAT64 embedding loopback"},
		{"64:ff9b::808:808", true, "NAT64 embedding 8.8.8.8"},
		{"64:ff9b:1::808:808", false, "local-use NAT64 64:ff9b:1::/48"},
		{"64:ff9b:1:ffff::1", false, "local-use NAT64 64:ff9b:1::/48"},
		{"64:ff9b:0:1::808:808", false, "inside 64:ff9b::/32 but not the /96"},
		{"100::1", false, "discard-only 100::/64"},
		{"100:0:0:1::1", false, "dummy prefix"},
		{"2001::1", false, "Teredo 2001::/32"},
		{"2001:0:4136:e378:8000:63bf:3fff:fdd2", false, "Teredo with an embedded address"},
		{"2001:1::1", false, "PCP anycast"},
		{"2001:2::1", false, "benchmarking 2001:2::/48"},
		{"2001:3::1", false, "AMT"},
		{"2001:4:112::1", false, "AS112-v6"},
		{"2001:10::1", false, "ORCHID (deprecated)"},
		{"2001:20::1", false, "ORCHIDv2"},
		{"2001:30::1", false, "Drone DET"},
		{"2001:1ff::1", false, "end of 2001::/23"},
		{"2001:200::1", true, "just past 2001::/23"},
		{"2001:db8::1", false, "documentation 2001:db8::/32"},
		{"3fff::1", false, "documentation 3fff::/20"},
		{"3fff:fff::1", false, "documentation 3fff::/20"},
		{"3fff:1000::1", true, "just past 3fff::/20"},
		{"2002:c0a8:101::1", false, "6to4 embedding 192.168.1.1"},
		{"2002:a00:1::1", false, "6to4 embedding 10.0.0.1"},
		{"2002:7f00:1::1", false, "6to4 embedding loopback"},
		{"2002:808:808::1", true, "6to4 embedding 8.8.8.8"},
		{"5f00::1", false, "SRv6 SIDs"},
		{"fc00::1", false, "unique-local"},
		{"fd12:3456::1", false, "unique-local"},
		{"fe80::1", false, "link-local"},
		{"febf::1", false, "link-local"},
		{"fec0::1", false, "site-local (deprecated)"},
		{"ff02::1", false, "multicast"},
		{"ff0e::1", false, "global multicast"},
		{"4000::1", false, "unallocated, outside 2000::/3"},
	}
	for _, c := range cases {
		ip := net.ParseIP(c.ip)
		if ip == nil {
			t.Fatalf("bad test address %s", c.ip)
		}
		if got := IsPublicIPv6([16]byte(ip.To16())); got != c.want {
			t.Errorf("IsPublicIPv6(%s) = %v, want %v (%s)", c.ip, got, c.want, c.why)
		}
	}
}

func TestPublicIPv4Table(t *testing.T) {
	cases := map[string]bool{
		"8.8.8.8": true, "1.1.1.1": true, "192.0.1.1": true, "198.51.99.1": true, "203.0.114.1": true,
		"0.1.2.3": false, "10.0.0.1": false, "100.64.0.1": false, "100.127.255.255": false, "127.0.0.1": false,
		"169.254.169.254": false, "172.16.0.1": false, "172.31.255.255": false, "192.0.0.8": false,
		"192.0.2.1": false, "192.88.99.1": false, "192.168.1.1": false, "198.18.0.1": false, "198.19.255.1": false,
		"198.51.100.7": false, "203.0.113.9": false, "224.0.0.1": false, "240.0.0.1": false, "255.255.255.255": false,
	}
	for s, want := range cases {
		if got := IsPublicIPv4([4]byte(net.ParseIP(s).To4())); got != want {
			t.Errorf("IsPublicIPv4(%s) = %v, want %v", s, got, want)
		}
	}
}
