package netguard

import (
	"net"
	"testing"
)

// IPv4-embedded IPv6 forms and the reserved IPv4 ranges that previously slipped
// past isBlockedIP. Negative tests for an SSRF primitive: every entry here is an
// address an attacker could otherwise use to reach an internal target.
func TestIsBlockedIP_EmbeddedAndReserved(t *testing.T) {
	blocked := []string{
		"::ffff:10.0.0.1",    // IPv4-mapped private
		"::ffff:127.0.0.1",   // IPv4-mapped loopback
		"::7f00:1",           // IPv4-compatible loopback (127.0.0.1)
		"::a00:1",            // IPv4-compatible 10.0.0.1
		"::c0a8:1",           // IPv4-compatible 192.168.0.1
		"64:ff9b::a00:1",     // NAT64 well-known prefix wrapping 10.0.0.1
		"64:ff9b::7f00:1",    // NAT64 wrapping 127.0.0.1
		"2002:a00:1::",       // 6to4 wrapping 10.0.0.1
		"2002:7f00:1::",      // 6to4 wrapping 127.0.0.1
		"192.0.0.1",          // 192.0.0.0/24
		"198.18.0.1",         // 198.18.0.0/15 benchmarking
		"198.19.255.255",     // 198.18.0.0/15 upper half
		"240.0.0.1",          // 240.0.0.0/4 reserved
		"255.255.255.255",    // limited broadcast
		"0.1.2.3",            // 0.0.0.0/8
		"fd00::1",            // unique-local (regression)
		"169.254.169.254",    // cloud metadata (regression)
		"::ffff:169.254.1.1", // mapped link-local
	}
	for _, s := range blocked {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Fatalf("unparsable test address %q", s)
		}
		if !isBlockedIP(ip) {
			t.Errorf("isBlockedIP(%s) = false, want true", s)
		}
	}

	allowed := []string{
		"8.8.8.8",
		"1.1.1.1",
		"2606:4700:4700::1111", // public IPv6
		"2002:0808:0808::",     // 6to4 wrapping public 8.8.8.8
		"64:ff9b::808:808",     // NAT64 wrapping public 8.8.8.8
	}
	for _, s := range allowed {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Fatalf("unparsable test address %q", s)
		}
		if isBlockedIP(ip) {
			t.Errorf("isBlockedIP(%s) = true, want false", s)
		}
	}
}
