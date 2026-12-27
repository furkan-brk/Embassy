// Deletes received envelopes after their retention period.

package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyfed"
)

// Inbound TTL sweeper (F-STO-10): received envelopes in STATE_DIR/inbox are
// deleted EMBASSY_BLOB_TTL (default 168h = 7 days) after arrival, checked
// every hour. Each deletion is audited as BLOB_EXPIRED.

// inboundTTLFromEnv parses EMBASSY_BLOB_TTL; invalid or below one hour falls
// back to the 7-day default.
func inboundTTLFromEnv() time.Duration {
	if v := strings.TrimSpace(os.Getenv("EMBASSY_BLOB_TTL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= time.Hour {
			return d
		}
		log.Printf("embassy: EMBASSY_BLOB_TTL %q ignored (want a duration ≥ 1h); using %s", v, embassyfed.DefaultInboundTTL)
	}
	return embassyfed.DefaultInboundTTL
}

// inboxSweeper is what the loop needs from the federation service.
type inboxSweeper interface {
	SweepInbox(ctx context.Context, now time.Time, ttl time.Duration) (int, error)
}

// runInboxSweeper sweeps now and then every interval until ctx ends.
func runInboxSweeper(ctx context.Context, s inboxSweeper, ttl, every time.Duration) {
	if every <= 0 {
		every = time.Hour
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if n, err := s.SweepInbox(ctx, time.Now(), ttl); err != nil {
			log.Printf("embassy: inbound TTL sweep: %v", err)
		} else if n > 0 {
			log.Printf("embassy: inbound TTL sweep removed %d envelope(s) older than %s", n, ttl)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
