package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// TestHealth_AllComponentsReportedAndLLMDisabledValid verifies F-GW-06 Step 1 & K-12:
//   - /health reports {db, rpc, llm, peers, chain_worker, listener_lag} each
//     with ok|degraded|down|disabled.
//   - On a pure requester node (LLMDisabled: true, K-12), llm is "disabled" and
//     overall status remains "ok" without triggering any alarm.
func TestHealth_AllComponentsReportedAndLLMDisabledValid(t *testing.T) {
	now := time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)
	audit := NewMemoryAuditRecorder()

	hm := NewHealthMonitor(HealthMonitorConfig{
		Probes: HealthProbes{
			DB:          func(context.Context) HealthStatus { return HealthStatusOK },
			RPC:         func(context.Context) HealthStatus { return HealthStatusOK },
			LLMDisabled: true, // K-12: pure requester node
			Peers:       func(context.Context) HealthStatus { return HealthStatusOK },
			ChainWorker: func(context.Context) HealthStatus { return HealthStatusOK },
			ListenerLag: func(context.Context) HealthStatus { return HealthStatusOK },
		},
		Audit: audit,
	})
	hm.SetClock(func() time.Time { return now })
	hm.ProbeOnce(context.Background())

	router := NewDashboardRouter(RouterConfig{
		HealthMonitor: hm,
		Audit:         audit,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health status = %d, want 200", rec.Code)
	}

	var report NodeHealthReport
	if err := json.NewDecoder(rec.Body).Decode(&report); err != nil {
		t.Fatalf("decode NodeHealthReport: %v", err)
	}
	if report.Status != HealthStatusOK {
		t.Fatalf("overall status = %q, want %q when llm is disabled (K-12)", report.Status, HealthStatusOK)
	}
	if report.DB != HealthStatusOK || report.RPC != HealthStatusOK || report.Peers != HealthStatusOK ||
		report.ChainWorker != HealthStatusOK || report.ListenerLag != HealthStatusOK {
		t.Fatalf("unexpected component statuses: %+v", report)
	}
	if report.LLM != HealthStatusDisabled {
		t.Fatalf("llm status = %q, want %q (K-12)", report.LLM, HealthStatusDisabled)
	}

	// Even after advancing clock by 10 minutes, llm: disabled must NEVER raise an alarm.
	now = now.Add(10 * time.Minute)
	hm.ProbeOnce(context.Background())
	if len(audit.Events()) != 0 {
		t.Fatalf("expected 0 HEALTH_ALERT audit events for llm:disabled, got %d", len(audit.Events()))
	}
}

// TestHealth_RPCDown2MinutesRaisesAlarmAndHysteresisCloses verifies F-GW-06 Step 2, §4 & §6:
//   - When RPC goes down, probes before 2 minutes report rpc="down" and overall
//     status="down", but do NOT raise a HEALTH_ALERT yet.
//   - Once RPC has been continuously down for 2 minutes (8 probes × 15s),
//     HEALTH_ALERT is emitted ONCE to AuditSink (and SSE) + PushAlertSink.
//   - Subsequent down probes do NOT duplicate the audit entry ("yalnız durum
//     değişiminde yazılır").
//   - Hysteresis (§6): 1st OK probe after alarm keeps the alarm active
//     (status="degraded") and emits nothing; 2nd consecutive OK probe closes
//     the alarm and emits a single "resolved" HEALTH_ALERT.
func TestHealth_RPCDown2MinutesRaisesAlarmAndHysteresisCloses(t *testing.T) {
	t0 := time.Date(2026, 11, 23, 20, 0, 0, 0, time.UTC)
	now := t0
	audit := NewMemoryAuditRecorder()

	rpcState := HealthStatusOK
	hm := NewHealthMonitor(HealthMonitorConfig{
		Probes: HealthProbes{
			DB:          func(context.Context) HealthStatus { return HealthStatusOK },
			RPC:         func(context.Context) HealthStatus { return rpcState },
			LLM:         func(context.Context) HealthStatus { return HealthStatusOK },
			Peers:       func(context.Context) HealthStatus { return HealthStatusOK },
			ChainWorker: func(context.Context) HealthStatus { return HealthStatusOK },
			ListenerLag: func(context.Context) HealthStatus { return HealthStatusOK },
		},
		ProbeInterval:      15 * time.Second,
		AlarmThreshold:     2 * time.Minute,
		RecoveryHysteresis: 2,
		Audit:              audit,
	})
	hm.SetClock(func() time.Time { return now })

	// 1. RPC goes down at t0.
	rpcState = HealthStatusDown
	rep0 := hm.ProbeOnce(context.Background())
	if rep0.RPC != HealthStatusDown || rep0.Status != HealthStatusDown {
		t.Fatalf("at t0 rpc=%s status=%s, want down/down", rep0.RPC, rep0.Status)
	}
	if len(audit.Events()) != 0 {
		t.Fatalf("alarm must not fire at t0 (0s down), got %d events", len(audit.Events()))
	}

	// 2. Probes at +15s, +30s, ..., +105s (1m45s < 2m threshold): still no alarm.
	for step := 1; step <= 7; step++ {
		now = t0.Add(time.Duration(step) * 15 * time.Second)
		hm.ProbeOnce(context.Background())
		if len(audit.Events()) != 0 {
			t.Fatalf("alarm fired early at +%v", now.Sub(t0))
		}
	}

	// 3. Probe at +120s (2 minutes down): alarm MUST fire (audit).
	now = t0.Add(2 * time.Minute)
	repAlarm := hm.ProbeOnce(context.Background())
	if len(repAlarm.ActiveAlarms) != 1 || repAlarm.ActiveAlarms[0] != ComponentRPC {
		t.Fatalf("expected active alarm on rpc at +2m, got %+v", repAlarm.ActiveAlarms)
	}
	events := audit.Events()
	if len(events) != 1 || events[0].EventType != AuditEventHealthAlert {
		t.Fatalf("expected 1 HEALTH_ALERT audit event at +2m, got %+v", events)
	}
	if events[0].PayloadRefs["component"] != ComponentRPC || events[0].PayloadRefs["alarm_state"] != "firing" {
		t.Fatalf("unexpected HEALTH_ALERT payload: %+v", events[0].PayloadRefs)
	}

	// 4. Probe at +135s and +150s while still down: NO duplicate audit ("yalnız durum değişiminde").
	now = t0.Add(2*time.Minute + 15*time.Second)
	hm.ProbeOnce(context.Background())
	now = t0.Add(2*time.Minute + 30*time.Second)
	hm.ProbeOnce(context.Background())
	if len(audit.Events()) != 1 {
		t.Fatalf("expected no duplicate HEALTH_ALERT while continuously down; audit=%d", len(audit.Events()))
	}

	// 5. Hysteresis check: RPC comes back online. 1st OK probe (+165s) does NOT close the alarm yet.
	rpcState = HealthStatusOK
	now = t0.Add(2*time.Minute + 45*time.Second)
	repHyst1 := hm.ProbeOnce(context.Background())
	if len(repHyst1.ActiveAlarms) != 1 || repHyst1.RPC != HealthStatusDegraded {
		t.Fatalf("after 1st OK probe (hysteresis 1/2), expected alarm still active and rpc=degraded, got %+v", repHyst1)
	}
	if len(audit.Events()) != 1 {
		t.Fatalf("alarm must not resolve on 1st OK probe, audit count=%d", len(audit.Events()))
	}

	// 6. 2nd consecutive OK probe (+180s) satisfies hysteresis -> alarm closes and emits "resolved".
	now = t0.Add(3 * time.Minute)
	repHyst2 := hm.ProbeOnce(context.Background())
	if len(repHyst2.ActiveAlarms) != 0 || repHyst2.RPC != HealthStatusOK || repHyst2.Status != HealthStatusOK {
		t.Fatalf("after 2nd consecutive OK probe, expected alarm cleared and status=ok, got %+v", repHyst2)
	}
	events = audit.Events()
	if len(events) != 2 || events[1].PayloadRefs["alarm_state"] != "resolved" {
		t.Fatalf("expected resolved HEALTH_ALERT on 2nd OK probe, got %+v", events)
	}
}

// RefreshAsync wakes the running Start loop immediately (e.g. after the vault
// is opened) and collapses overlapping calls into a single follow-up probe.
func TestHealth_RefreshAsyncProbesNowAndCoalesces(t *testing.T) {
	var peers atomic.Value
	peers.Store(HealthStatusDisabled)
	var runs atomic.Int32
	probed := make(chan struct{}, 8)
	hm := NewHealthMonitor(HealthMonitorConfig{
		Probes: HealthProbes{
			LLMDisabled: true,
			Peers: func(context.Context) HealthStatus {
				runs.Add(1)
				st := peers.Load().(HealthStatus)
				probed <- struct{}{}
				return st
			},
		},
		ProbeInterval: time.Hour, // prove refresh does not wait for the tick
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer hm.Close()

	hm.Start(ctx)
	<-probed
	if got := hm.Snapshot().Peers; got != HealthStatusDisabled {
		t.Fatalf("before unlock peers = %s, want disabled", got)
	}

	peers.Store(HealthStatusOK)
	hm.RefreshAsync()
	hm.RefreshAsync()
	hm.RefreshAsync()

	select {
	case <-probed:
	case <-time.After(2 * time.Second):
		t.Fatal("RefreshAsync did not run a probe")
	}
	deadline := time.Now().Add(2 * time.Second)
	for hm.Snapshot().Peers != HealthStatusOK && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := hm.Snapshot().Peers; got != HealthStatusOK {
		t.Fatalf("after refresh peers = %s, want ok", got)
	}
	if n := runs.Load(); n > 3 {
		t.Fatalf("expected coalesced refresh, got %d total probe runs", n)
	}
}
