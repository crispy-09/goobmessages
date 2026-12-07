// Package urlsafe guards fetches and link opens for URLs that come from message or conversation data
// (untrusted). Port of URLSafety from the Mac app.
package urlsafe

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

var blockedSuffixes = []string{".localhost", ".local", ".internal", ".lan", ".home.arpa", ".intranet", ".corp"}

// IsPublicHTTPS: https only, public host. Refuses localhost/.local/.internal/…, single-label hosts, non-ASCII or
// odd characters, IPv6 literals, userinfo, and IPv4 literals unless canonical dotted-quad in a public range.
// Resolvers also accept forms like 0x7f.0.0.1, 127.1 or 017.0.0.1, so any host whose last label is numeric/hex
// is treated as an IP.
func IsPublicHTTPS(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil || u.Opaque != "" {
		return false
	}
	if p := u.Port(); p != "" && p != "443" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimSuffix(host, ".")
	if host == "" {
		return false
	}
	for _, r := range host {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_') {
			return false // also rejects IPv6 literals and percent-encoding
		}
	}
	if host == "localhost" {
		return false
	}
	for _, s := range blockedSuffixes {
		if strings.HasSuffix(host, s) {
			return false
		}
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if l == "" {
			return false
		}
	}
	last := labels[len(labels)-1]
	if allDigits(last) || strings.HasPrefix(last, "0x") {
		if len(labels) != 4 {
			return false
		}
		var b [4]byte
		for i, l := range labels {
			if !allDigits(l) || (l != "0" && strings.HasPrefix(l, "0")) {
				return false
			}
			v, err := strconv.Atoi(l)
			if err != nil || v > 255 {
				return false
			}
			b[i] = byte(v)
		}
		return IsPublicIPv4(b)
	}
	return true
}

// IsPublicIPv4 rejects every range of the IANA IPv4 special-purpose registry that isn't globally reachable, and
// the deprecated 6to4 relay anycast: this network, private, CGNAT, loopback, link-local, IETF protocol
// assignments, the three documentation ranges, benchmarking, multicast, reserved and broadcast.
func IsPublicIPv4(b [4]byte) bool {
	a, c, d := b[0], b[1], b[2]
	switch {
	case a == 0, a == 10, a == 127:
		return false
	case a == 100 && c >= 64 && c <= 127: // 100.64.0.0/10 shared (CGNAT)
		return false
	case a == 169 && c == 254: // link-local
		return false
	case a == 172 && c >= 16 && c <= 31:
		return false
	case a == 192 && c == 168:
		return false
	case a == 192 && c == 0 && (d == 0 || d == 2): // IETF protocol assignments, TEST-NET-1
		return false
	case a == 192 && c == 88 && d == 99: // 6to4 relay anycast (deprecated)
		return false
	case a == 198 && (c == 18 || c == 19): // benchmarking
		return false
	case a == 198 && c == 51 && d == 100, a == 203 && c == 0 && d == 113: // TEST-NET-2, TEST-NET-3
		return false
	case a >= 224: // multicast, reserved, broadcast
		return false
	}
	return true
}

// IsPublicIPv6 allows only global unicast (2000::/3) outside the special-purpose ranges, checked against the IANA
// IPv6 special-purpose registry. IPv4-mapped (::ffff:0:0/96), well-known NAT64 (64:ff9b::/96) and 6to4
// (2002::/16) addresses are judged by the IPv4 address they carry. Refused, beyond everything outside 2000::/3
// (unspecified, loopback, IPv4-compatible, discard-only 100::/64, local-use NAT64 64:ff9b:1::/48, SRv6 5f00::/16,
// unique-local, link-local, site-local, multicast): IETF protocol assignments 2001::/23 (Teredo 2001::/32,
// benchmarking, ORCHID and ORCHIDv2, AMT, AS112, DET and the anycast addresses among them), documentation
// 2001:db8::/32 and 3fff::/20.
func IsPublicIPv6(b [16]byte) bool {
	zero := func(from, to int) bool {
		for _, v := range b[from:to] {
			if v != 0 {
				return false
			}
		}
		return true
	}
	v4 := func(i int) [4]byte { return [4]byte{b[i], b[i+1], b[i+2], b[i+3]} }
	switch {
	case zero(0, 10) && b[10] == 0xff && b[11] == 0xff: // ::ffff:0:0/96
		return IsPublicIPv4(v4(12))
	case b[0] == 0x00 && b[1] == 0x64 && b[2] == 0xff && b[3] == 0x9b && zero(4, 12): // 64:ff9b::/96
		return IsPublicIPv4(v4(12))
	case b[0]&0xe0 != 0x20: // outside 2000::/3
		return false
	case b[0] == 0x20 && b[1] == 0x01 && b[2] < 0x02: // 2001::/23
		return false
	case b[0] == 0x20 && b[1] == 0x01 && b[2] == 0x0d && b[3] == 0xb8: // 2001:db8::/32
		return false
	case b[0] == 0x3f && b[1] == 0xff && b[2]&0xf0 == 0x00: // 3fff::/20
		return false
	case b[0] == 0x20 && b[1] == 0x02: // 6to4
		return IsPublicIPv4(v4(2))
	}
	return true
}

// IsPublicIP checks a resolved address (used when dialing, so DNS answers can't point fetches at the LAN).
func IsPublicIP(ip net.IP) bool {
	if v4 := ip.To4(); v4 != nil {
		return IsPublicIPv4([4]byte(v4))
	}
	if v6 := ip.To16(); v6 != nil {
		return IsPublicIPv6([16]byte(v6))
	}
	return false
}

var googleOwned = []string{"google.com", "googleusercontent.com", "ggpht.com", "gstatic.com", "googleapis.com"}

// IsGoogleOwned reports whether the URL's host is a Google domain (or subdomain).
func IsGoogleOwned(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	for _, d := range googleOwned {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// IsOpenableLink allows only http(s) and mailto/tel links to be handed to the OS from message text.
func IsOpenableLink(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.Host != "" && u.User == nil
	case "mailto", "tel":
		return u.Opaque != ""
	}
	return false
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
