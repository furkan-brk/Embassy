// Finds services on the allowed network ranges.

package pathfinder

// network.go sweeps the operator-configured CIDRs for open TCP ports and
// probes each. This is a scanner: it runs ONLY over ranges the customer put in
// PATHFINDER_SCAN_CIDRS (legacy DISCOVER_SCAN_CIDRS), on their own network,
// and every dial and probe still passes the
// SSRF guard (whose allow-list must include those same ranges). It never
// touches a range that was not explicitly opted in.

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/safego"
)

// maxScanHosts caps how many host addresses a single sweep expands to, so a
// wide CIDR (e.g. a /16) can't turn into a runaway scan.
const maxScanHosts = 4096

// dialTimeout bounds one TCP connect attempt during the port sweep.
const dialTimeout = 2 * time.Second

// scanNetwork expands the configured CIDRs, TCP-sweeps the port list, and
// probes every open host:port.
func (e *Engine) scanNetwork(ctx context.Context) []discovery.Candidate {
	hosts := expandCIDRs(e.cfg.CIDRs, maxScanHosts)

	type hp struct {
		host string
		port int
	}
	var open []hp
	var mu sync.Mutex

	var wg sync.WaitGroup
	sema := make(chan struct{}, e.cfg.Concurrency)
	for _, host := range hosts {
		for _, port := range e.cfg.Ports {
			wg.Add(1)
			sema <- struct{}{}
			host, port := host, port
			safego.Go("pathfinder-network-dial", func() {
				defer wg.Done()
				defer func() { <-sema }()
				addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
				// The sweep dial goes through the guard too, so even the raw TCP
				// connect cannot reach a range outside the allow-list.
				dctx, cancel := context.WithTimeout(ctx, dialTimeout)
				conn, err := e.guard.DialContext(dctx, "tcp", addr)
				cancel()
				if err != nil {
					return
				}
				conn.Close()
				mu.Lock()
				open = append(open, hp{host, port})
				mu.Unlock()
			})
		}
	}
	wg.Wait()

	var out []discovery.Candidate
	var pwg sync.WaitGroup
	for _, o := range open {
		pwg.Add(1)
		sema <- struct{}{}
		o := o
		safego.Go("pathfinder-network-probe", func() {
			defer pwg.Done()
			defer func() { <-sema }()
			base := fmt.Sprintf("http://%s:%d", o.host, o.port)
			if cand, ok := e.probe(ctx, "network", fmt.Sprintf("%s:%d", o.host, o.port), base); ok {
				mu.Lock()
				out = append(out, cand)
				mu.Unlock()
			}
		})
	}
	pwg.Wait()
	return out
}

// expandCIDRs enumerates host addresses across the given CIDRs, stopping at
// limit. A bare "host" or "host/32" yields a single address.
func expandCIDRs(cidrs []string, limit int) []string {
	var out []string
	for _, c := range cidrs {
		ip, ipnet, err := net.ParseCIDR(c)
		if err != nil {
			if parsed := net.ParseIP(c); parsed != nil {
				out = append(out, parsed.String())
			}
			continue
		}
		for cur := cloneIP(ip.Mask(ipnet.Mask)); ipnet.Contains(cur); incIP(cur) {
			out = append(out, cur.String())
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

func cloneIP(ip net.IP) net.IP {
	dup := make(net.IP, len(ip))
	copy(dup, ip)
	return dup
}

func incIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}
