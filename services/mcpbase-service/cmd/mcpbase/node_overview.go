// Numbers on the panel's Overview page.

package main

import (
	"context"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/models"
)

// Omit disabled subsystems, so a missing source is never reported as a zero.
func (p *dashboardNodePort) Overview(ctx context.Context) (map[string]any, error) {
	start := time.Now()
	n := p.node
	out := map[string]any{}
	if p.health != nil {
		out["latency_ms"] = p.health.Latencies()
	}
	if n.db != nil && n.fed != nil {
		var active, received, disputes int64
		db := n.db.WithContext(ctx)
		if err := db.Table("embassy_report_agreements").Where("status = ?", "active").Count(&active).Error; err != nil {
			return nil, err
		}
		if err := db.Table("embassy_inbound_reports").Where("status IN ?", []string{"verified", "verified_with_violations"}).Count(&received).Error; err != nil {
			return nil, err
		}
		if err := db.Table("embassy_inbound_reports").Where("status = ?", "disputed").Count(&disputes).Error; err != nil {
			return nil, err
		}
		out["agreements"], out["received"], out["disputes"] = active, received, disputes
	}
	if n.gate != nil && n.gate.Catalog != nil {
		out["tools"] = len(n.gate.Catalog.Entries("", nil))
	}
	// Local reports and messages sent to peers both count as delivered, as on
	// the Delivery screen. A requester-only node has no report store but
	// still sends to peers, so either source alone makes the figure real.
	if n.store != nil || n.fed != nil {
		delivered, retries := 0, 0
		if n.store != nil {
			_, err := n.store.ListReports(func(r embassy.Report) bool {
				if r.State == embassy.StateReportDelivered {
					delivered++
				}
				if r.Attempts > 1 {
					retries += int(r.Attempts) - 1
				}
				return false
			})
			if err != nil {
				return nil, err
			}
		}
		if n.fed != nil {
			rows, err := n.fed.PeerDeliveries(ctx)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				if row.State == models.OutboxStateDelivered {
					delivered++
				}
				if row.Attempts > 1 {
					retries += int(row.Attempts) - 1
				}
			}
		}
		out["delivered"], out["retries"] = delivered, retries
	}
	out["elapsed_ms"] = time.Since(start).Milliseconds()
	return out, nil
}
