// Package netguard is the shared SSRF wall for outbound URLs. It validates that
// a URL's resolved host is a public address (rejecting loopback / link-local /
// private / unique-local / CGNAT ranges) unless an operator explicitly allow-
// lists a CIDR, and offers a size-capped Fetch built on top of that check.
//
// It was extracted from services/embassy so both the MCP bridge (spec fetches,
// tool invocations) and the workspace workflow importer (fetch-from-URL) share
// one implementation.
package netguard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Guard validates that an outbound URL is safe to call. Operators expose
// internal services on purpose by adding their CIDR to the allow-list (e.g.
// config.AllowedToolCIDRs), which re-permits an otherwise-blocked range.
type Guard struct {
	allow []*net.IPNet
	// lookup resolves a hostname; nil means net.LookupIP. Only WithLookup sets
	// it.
	lookup func(host string) ([]net.IP, error)
	// noRedirects makes every 3xx a hard error (WithoutRedirects).
	noRedirects bool
	// strict refuses every address outside the allow-list, public ones
	// included (WithStrictAllowList).
	strict bool
	// bodyLimitErr makes Fetch/Do fail with ErrBodyTooLarge instead of
	// cutting the body at the limit (WithBodyLimitError).
	bodyLimitErr bool
}

// ErrRedirectBlocked is returned when a guard built WithoutRedirects meets a
// 3xx answer. The Embassy node uses this mode (F-MCP-01): an upstream that
// redirects must be configured with its final URL instead.
var ErrRedirectBlocked = errors.New("ssrf: redirects are disabled for this destination")

// ErrBlocked matches (errors.Is) every refusal of a destination: an address
// that is blocked or outside a strict allow-list, a non-canonical numeric
// host, an unresolvable host, a bad scheme. The error text is unchanged; the
// sentinel lets callers map a refusal to a typed error (ErrSSRFBlocked).
var ErrBlocked = errors.New("ssrf: destination blocked")

// ErrBodyTooLarge is returned by Fetch/Do on a guard built
// WithBodyLimitError when the body is larger than the caller's limit.
var ErrBodyTooLarge = errors.New("ssrf: response body exceeds the limit")

type blockedError struct{ msg string }

func (e *blockedError) Error() string        { return e.msg }
func (e *blockedError) Is(target error) bool { return target == ErrBlocked }

func blocked(format string, args ...any) error {
	return &blockedError{msg: fmt.Sprintf(format, args...)}
}

// WithStrictAllowList returns a copy of g that refuses every address outside
// the allow-list, public addresses included. The Embassy node uses it
// (F-MCP-01, SDD 3.2.2): tool calls go to ALLOWED_TOOL_CIDRS and nowhere else.
func (g *Guard) WithStrictAllowList() *Guard {
	clone := *g
	clone.strict = true
	return &clone
}

// WithBodyLimitError returns a copy of g whose Fetch/Do reject a body larger
// than the limit (ErrBodyTooLarge) instead of silently cutting it.
func (g *Guard) WithBodyLimitError() *Guard {
	clone := *g
	clone.bodyLimitErr = true
	return &clone
}

// Allows reports whether ip passes the guard's address policy.
func (g *Guard) Allows(ip net.IP) bool {
	if g.allowed(ip) {
		return true
	}
	return !g.strict && !isBlockedIP(ip)
}

// CoversCIDR reports whether the whole range cidr lies inside one allow-listed
// range (used to keep discovery scans inside ALLOWED_TOOL_CIDRS, NFR-X7).
func (g *Guard) CoversCIDR(cidr string) (bool, error) {
	_, n, err := net.ParseCIDR(strings.TrimSpace(cidr))
	if err != nil {
		return false, fmt.Errorf("ssrf: invalid CIDR %q: %w", cidr, err)
	}
	ones, bits := n.Mask.Size()
	for _, a := range g.allow {
		aOnes, aBits := a.Mask.Size()
		if aBits == bits && aOnes <= ones && a.Contains(n.IP) {
			return true, nil
		}
	}
	return false, nil
}

// WithoutRedirects returns a copy of g that refuses to follow any redirect,
// whatever its target. Platform callers keep the default (redirects followed,
// each hop re-checked); the on-prem node turns them off.
func (g *Guard) WithoutRedirects() *Guard {
	clone := *g
	clone.noRedirects = true
	return &clone
}

// WithLookup returns a copy of g that resolves hostnames with fn instead of
// net.LookupIP. It exists so tests can simulate a DNS answer that changes
// between Check and dial (rebinding); production code has no reason to call it.
func (g *Guard) WithLookup(fn func(host string) ([]net.IP, error)) *Guard {
	clone := *g
	clone.lookup = fn
	return &clone
}

// New builds a Guard from a list of allow-listed CIDRs. Malformed entries are
// ignored.
func New(cidrs []string) *Guard {
	g := &Guard{}
	for _, c := range cidrs {
		if _, n, err := net.ParseCIDR(strings.TrimSpace(c)); err == nil {
			g.allow = append(g.allow, n)
		}
	}
	return g
}

// Check resolves the URL host and rejects it if any resolved IP is private and
// not explicitly allow-listed. An unresolvable host is rejected.
func (g *Guard) Check(rawURL string) error {
	u, ips, err := g.resolve(rawURL)
	if err != nil {
		return err
	}

	for _, ip := range ips {
		if g.allowed(ip) {
			continue
		}
		if g.strict {
			return blocked("ssrf: host %q resolves to %s, outside the allow-list", u.Hostname(), ip)
		}
		if isBlockedIP(ip) {
			return blocked("ssrf: host %q resolves to a blocked address (%s)", u.Hostname(), ip)
		}
	}
	return nil
}

// resolve parses and resolves a URL once. Check uses the result for policy
// validation, while the guarded transport uses the same resolution strategy
// before dialing so a DNS answer cannot silently change between validation and
// connection setup.
func (g *Guard) resolve(rawURL string) (*url.URL, []net.IP, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, fmt.Errorf("ssrf: invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, nil, blocked("ssrf: scheme %q not allowed", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, nil, blocked("ssrf: empty host")
	}

	if ip := net.ParseIP(host); ip != nil {
		return u, []net.IP{ip}, nil
	}
	if strings.Contains(host, "%") {
		return nil, nil, blocked("ssrf: host %q carries an IPv6 zone", host)
	}
	if numericHost(host) {
		// 2130706433, 0177.0.0.1, 0x7f.1, 127.1 … are not canonical IPs, but
		// some resolvers (inet_aton) turn them into one. Never let a resolver
		// decide: a real hostname has a non-numeric label.
		return nil, nil, blocked("ssrf: host %q is a non-canonical numeric address", host)
	}
	lookup := net.LookupIP
	if g.lookup != nil {
		lookup = g.lookup
	}
	resolved, err := lookup(host)
	if err != nil || len(resolved) == 0 {
		return nil, nil, blocked("ssrf: cannot resolve host %q", host)
	}
	return u, resolved, nil
}

// Fetch Check-validates rawURL, then GETs it with the given client (nil →
// http.DefaultClient), returning at most limit bytes of the body. A non-200
// status is an error.
func (g *Guard) Fetch(client *http.Client, rawURL string, limit int64) ([]byte, error) {
	if err := g.Check(rawURL); err != nil {
		return nil, err
	}
	resp, err := g.guardedClient(client).Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned %d", resp.StatusCode)
	}
	return g.readLimited(resp.Body, limit)
}

// readLimited reads at most limit bytes; with bodyLimitErr a longer body is
// an ErrBodyTooLarge instead of a silent cut.
func (g *Guard) readLimited(r io.Reader, limit int64) ([]byte, error) {
	if !g.bodyLimitErr {
		return io.ReadAll(io.LimitReader(r, limit))
	}
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%w (%d bytes)", ErrBodyTooLarge, limit)
	}
	return body, nil
}

// Do Check-validates req's URL, then executes it as-is (any method, headers,
// body already set by the caller) with the given client (nil → http.DefaultClient),
// returning the status code and at most limit bytes of the response body. Unlike
// Fetch this does not reject non-200 responses — callers that need the body of
// an error response (e.g. an http-node reporting upstream failure) get it back.
func (g *Guard) Do(client *http.Client, req *http.Request, limit int64) ([]byte, int, error) {
	if err := g.Check(req.URL.String()); err != nil {
		return nil, 0, err
	}
	resp, err := g.guardedClient(client).Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := g.readLimited(resp.Body, limit)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

// DoResponse Check-validates req's URL, then executes it as-is and returns the
// raw *http.Response WITHOUT reading or closing the body. The caller owns the
// body and MUST close it.
//
// Do covers the common "read a bounded body" case; this variant exists for the
// two things Do cannot express: reading response *headers* (e.g. the MCP
// Mcp-Session-Id) and consuming a long-lived streaming body (Server-Sent
// Events). The same SSRF guarantees apply — URL checked, redirects re-checked,
// dial pinned to the validated IP, environment proxies disabled — so callers
// must bound the body themselves (io.LimitReader) and cancel via the request
// context.
func (g *Guard) DoResponse(client *http.Client, req *http.Request) (*http.Response, error) {
	if err := g.Check(req.URL.String()); err != nil {
		return nil, err
	}
	return g.guardedClient(client).Do(req)
}

// guardedClient clones the caller's client so timeouts and authentication
// settings are preserved without mutating shared state. Redirects are checked
// again and the transport dials the validated IP directly, preventing a DNS
// rebinding between Check and the actual connection. Environment proxies are
// disabled because a proxy would otherwise hide the final destination from
// this SSRF boundary.
func (g *Guard) guardedClient(client *http.Client) *http.Client {
	if client == nil {
		client = http.DefaultClient
	}
	clone := *client

	transport, ok := clone.Transport.(*http.Transport)
	if !ok {
		if clone.Transport == nil {
			transport = http.DefaultTransport.(*http.Transport).Clone()
			ok = true
		} else {
			// A custom RoundTripper cannot be given a pinned dialer, so the
			// dial-time rebinding check is unavailable. Check + CheckRedirect
			// still apply; say so loudly rather than fail silently.
			log.Printf("[netguard] transport %T is not *http.Transport: dial-IP pinning and proxy disabling are NOT applied", clone.Transport)
		}
	}
	if ok {
		transport = transport.Clone()
		transport.Proxy = nil
		baseDialContext := transport.DialContext
		if baseDialContext == nil {
			dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
			baseDialContext = dialer.DialContext
		}
		transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("ssrf: invalid dial address %q: %w", address, err)
			}
			ip, err := g.dialIP(host)
			if err != nil {
				return nil, err
			}
			return baseDialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		}
		clone.Transport = transport
	}

	previousRedirect := clone.CheckRedirect
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if g.noRedirects {
			return fmt.Errorf("%w (to %s://%s)", ErrRedirectBlocked, req.URL.Scheme, req.URL.Host)
		}
		if err := g.Check(req.URL.String()); err != nil {
			return err
		}
		if previousRedirect != nil {
			return previousRedirect(req, via)
		}
		if len(via) >= 10 {
			return fmt.Errorf("ssrf: stopped after 10 redirects")
		}
		return nil
	}
	return &clone
}

// dialIP resolves and validates a host immediately before dialing, then
// returns a concrete IP so the connection cannot follow a different DNS
// answer after validation.
func (g *Guard) dialIP(host string) (net.IP, error) {
	_, ips, err := g.resolve("http://" + net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if g.allowed(ip) {
			continue
		}
		if g.strict {
			return nil, blocked("ssrf: host %q resolves to %s, outside the allow-list", host, ip)
		}
		if isBlockedIP(ip) {
			return nil, blocked("ssrf: host %q resolves to a blocked address (%s)", host, ip)
		}
	}
	return ips[0], nil
}

// DialContext is a net.Dialer-shaped dial that validates the destination at
// connect time and connects to the exact IP it validated, so a DNS answer that
// changes between check and connect cannot reach a blocked range. It is the
// primitive for components that must proxy raw TCP (CONNECT tunnels) rather
// than make HTTP requests through guardedClient.
func (g *Guard) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("ssrf: invalid dial address %q: %w", address, err)
	}
	ip, err := g.dialIP(host)
	if err != nil {
		return nil, err
	}
	d := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	return d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
}

// numericHost reports whether every dot-separated label of host is a decimal,
// octal (leading 0) or hex (0x) number — the inet_aton spellings of an IPv4
// address. Canonical dotted quads never reach here (net.ParseIP took them).
func numericHost(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		digits := label
		if strings.HasPrefix(label, "0x") {
			digits = label[2:]
			if digits == "" {
				return true // "0x" alone is still a numeric spelling
			}
			for _, c := range digits {
				if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
					return false
				}
			}
			continue
		}
		if digits == "" {
			return false
		}
		for _, c := range digits {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

func (g *Guard) allowed(ip net.IP) bool {
	for _, n := range g.allow {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// isBlockedIP reports whether an IP is in a range we refuse by default.
func isBlockedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	if ip4 := embeddedIPv4(ip); ip4 != nil {
		switch {
		case ip4[0] == 0:
			return true // 0.0.0.0/8 ("this network")
		case ip4[0] == 10:
			return true // 10.0.0.0/8
		case ip4[0] == 127:
			return true // 127.0.0.0/8 (loopback reached via an embedded form)
		case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
			return true // 172.16.0.0/12
		case ip4[0] == 192 && ip4[1] == 168:
			return true // 192.168.0.0/16
		case ip4[0] == 192 && ip4[1] == 0 && ip4[2] == 0:
			return true // 192.0.0.0/24 (IETF protocol assignments)
		case ip4[0] == 192 && ip4[1] == 0 && ip4[2] == 2:
			return true // 192.0.2.0/24 (TEST-NET-1)
		case ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19):
			return true // 198.18.0.0/15 (benchmarking)
		case ip4[0] == 198 && ip4[1] == 51 && ip4[2] == 100:
			return true // 198.51.100.0/24 (TEST-NET-2)
		case ip4[0] == 203 && ip4[1] == 0 && ip4[2] == 113:
			return true // 203.0.113.0/24 (TEST-NET-3)
		case ip4[0] == 169 && ip4[1] == 254:
			return true // 169.254.0.0/16 (link-local; covered above too)
		case ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127:
			return true // 100.64.0.0/10 (CGNAT)
		case ip4[0] >= 240:
			return true // 240.0.0.0/4 reserved, incl. 255.255.255.255
		}
		return false
	}
	if len(ip) != net.IPv6len {
		return false
	}
	// fc00::/7 unique-local. (6to4 / NAT64 / v4-compatible forms never reach
	// here — embeddedIPv4 unwraps them into the IPv4 checks above.)
	return (ip[0] & 0xfe) == 0xfc
}

// embeddedIPv4 returns the IPv4 address an IP carries, covering the plain v4
// form, IPv4-mapped (::ffff:a.b.c.d), IPv4-compatible (::a.b.c.d), NAT64
// (64:ff9b::/96 and 64:ff9b:1::/48's /96 prefix) and 6to4 (2002:AABB:CCDD::/48)
// — each of which can otherwise smuggle a private v4 target past the v4 checks.
func embeddedIPv4(ip net.IP) net.IP {
	if ip4 := ip.To4(); ip4 != nil {
		return ip4
	}
	if len(ip) != net.IPv6len {
		return nil
	}
	// 6to4: the v4 address sits in bytes 2..5.
	if ip[0] == 0x20 && ip[1] == 0x02 {
		return net.IPv4(ip[2], ip[3], ip[4], ip[5]).To4()
	}
	// NAT64 well-known prefix 64:ff9b::/96 — v4 in the low 32 bits.
	if ip[0] == 0x00 && ip[1] == 0x64 && ip[2] == 0xff && ip[3] == 0x9b {
		return net.IPv4(ip[12], ip[13], ip[14], ip[15]).To4()
	}
	// IPv4-compatible ::a.b.c.d (first 12 bytes zero). To4 already handles the
	// mapped form, but not this one when the low bytes look like a small int.
	for _, b := range ip[:12] {
		if b != 0 {
			return nil
		}
	}
	return net.IPv4(ip[12], ip[13], ip[14], ip[15]).To4()
}
