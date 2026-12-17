package gateway

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// HealthStatus represents the health state of a monitored node dependency
// (Plan §6.1, §8 F-GW-06, §15 K-12).
type HealthStatus string

const (
	HealthStatusOK       HealthStatus = "ok"
	HealthStatusDegraded HealthStatus = "degraded"
	HealthStatusDown     HealthStatus = "down"
	HealthStatusDisabled HealthStatus = "disabled"
)

// Monitored component names for /health (F-GW-06 §3).
const (
	ComponentDB          = "db"
	ComponentRPC         = "rpc"
	ComponentLLM         = "llm"
	ComponentPeers       = "peers"
	ComponentChainWorker = "chain_worker"
	ComponentListenerLag = "listener_lag"
)

// Default health monitor timing and hysteresis values (Plan §3.12, §3.13 UC-B4, §8 F-GW-06).
const (
	DefaultHealthProbeInterval  = 15 * time.Second
	DefaultHealthAlarmThreshold = 2 * time.Minute
	DefaultRecoveryHysteresis   = 2 // 2 consecutive OK probes required to close an active alarm
)

// ComponentProbeFunc probes one dependency and returns its current HealthStatus.
type ComponentProbeFunc func(ctx context.Context) HealthStatus

// PushAlertSink receives content-free health alarm notifications (for FCM push
// in F-GW-10).
type PushAlertSink interface {
	SendHealthPush(ctx context.Context, component string, status HealthStatus, alarmState string)
}

// PushAlertSinkFunc adapts a function to PushAlertSink.
type PushAlertSinkFunc func(ctx context.Context, component string, status HealthStatus, alarmState string)

// SendHealthPush calls f(ctx, component, status, alarmState).
func (f PushAlertSinkFunc) SendHealthPush(ctx context.Context, component string, status HealthStatus, alarmState string) {
	f(ctx, component, status, alarmState)
}

// NodeHealthReport is the JSON payload returned by GET /health and
// GET /api/v1/health (F-GW-06 §3).
type NodeHealthReport struct {
	Status       HealthStatus `json:"status"`
	Version      string       `json:"version,omitempty"`
	DB           HealthStatus `json:"db"`
	RPC          HealthStatus `json:"rpc"`
	LLM          HealthStatus `json:"llm"`
	Peers        HealthStatus `json:"peers"`
	ChainWorker  HealthStatus `json:"chain_worker"`
	ListenerLag  HealthStatus `json:"listener_lag"`
	ActiveAlarms []string     `json:"active_alarms,omitempty"`
	CheckedAt    int64        `json:"checked_at"` // UTC unix ms
}

// ToMap converts NodeHealthReport into a map[string]any for NodePort.GetHealth.
func (r NodeHealthReport) ToMap() map[string]any {
	m := map[string]any{
		"status":       string(r.Status),
		"db":           string(r.DB),
		"rpc":          string(r.RPC),
		"llm":          string(r.LLM),
		"peers":        string(r.Peers),
		"chain_worker": string(r.ChainWorker),
		"listener_lag": string(r.ListenerLag),
		"checked_at":   r.CheckedAt,
	}
	if r.Version != "" {
		m["version"] = r.Version
	}
	if len(r.ActiveAlarms) > 0 {
		m["active_alarms"] = r.ActiveAlarms
	}
	return m
}

// HealthProbes holds the probe callbacks for each of the 6 node dependencies.
// Any nil probe defaults to returning HealthStatusOK (or HealthStatusDisabled
// for LLM when LLMDisabled is true per Decision K-12).
type HealthProbes struct {
	DB          ComponentProbeFunc
	RPC         ComponentProbeFunc
	LLM         ComponentProbeFunc
	Peers       ComponentProbeFunc
	ChainWorker ComponentProbeFunc
	ListenerLag ComponentProbeFunc

	// LLMDisabled marks this node as a pure requester where local Ollama/LLM is
	// intentionally not used (Plan §3.1, §15 K-12: "llm: disabled" is a valid
	// healthy state).
	LLMDisabled bool
}

type componentTracker struct {
	current       HealthStatus
	downSince     time.Time
	alarmActive   bool
	consecutiveOK int
}

// HealthMonitorConfig configures HealthMonitor (F-GW-06).
type HealthMonitorConfig struct {
	Probes             HealthProbes
	ProbeInterval      time.Duration
	AlarmThreshold     time.Duration
	RecoveryHysteresis int
	Audit              AuditSink
	Push               PushAlertSink
}

// HealthMonitor periodically probes the node's dependencies every 15 seconds,
// raises a HEALTH_ALERT (audit + SSE + push) only on state transitions when a
// component remains down for >= 2 minutes, and requires 2 consecutive OK probes
// (hysteresis) before closing an active alarm (F-GW-06).
type HealthMonitor struct {
	mu                 sync.Mutex
	probes             HealthProbes
	probeInterval      time.Duration
	alarmThreshold     time.Duration
	recoveryHysteresis int
	audit              AuditSink
	push               PushAlertSink
	latency            map[string]int64
	trackers           map[string]*componentTracker
	lastCheckedAt      time.Time
	nowFunc            func() time.Time
	stopOnce           sync.Once
	stopCh             chan struct{}
}

var monitoredComponentOrder = []string{
	ComponentDB,
	ComponentRPC,
	ComponentLLM,
	ComponentPeers,
	ComponentChainWorker,
	ComponentListenerLag,
}

// NewHealthMonitor constructs a HealthMonitor and performs an initial state
// initialization without firing alarms. Call Start(ctx) to run the 15s background
// loop, or ProbeOnce(ctx) in deterministic unit tests.
func NewHealthMonitor(cfg HealthMonitorConfig) *HealthMonitor {
	interval := cfg.ProbeInterval
	if interval <= 0 {
		interval = DefaultHealthProbeInterval
	}
	threshold := cfg.AlarmThreshold
	if threshold <= 0 {
		threshold = DefaultHealthAlarmThreshold
	}
	hysteresis := cfg.RecoveryHysteresis
	if hysteresis <= 0 {
		hysteresis = DefaultRecoveryHysteresis
	}

	trackers := make(map[string]*componentTracker, len(monitoredComponentOrder))
	for _, name := range monitoredComponentOrder {
		initial := HealthStatusOK
		if name == ComponentLLM && cfg.Probes.LLMDisabled {
			initial = HealthStatusDisabled
		}
		trackers[name] = &componentTracker{
			current: initial,
		}
	}

	return &HealthMonitor{
		probes:             cfg.Probes,
		probeInterval:      interval,
		alarmThreshold:     threshold,
		recoveryHysteresis: hysteresis,
		audit:              cfg.Audit,
		push:               cfg.Push,
		trackers:           trackers,
		nowFunc:            func() time.Time { return time.Now().UTC() },
		stopCh:             make(chan struct{}),
	}
}

// SetClock overrides the time source for deterministic unit testing.
func (hm *HealthMonitor) SetClock(now func() time.Time) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if now != nil {
		hm.nowFunc = now
	}
}

// Start launches the periodic 15-second probe loop in the background until ctx
// is cancelled or Close() is called.
func (hm *HealthMonitor) Start(ctx context.Context) {
	hm.ProbeOnce(ctx)
	go func() {
		ticker := time.NewTicker(hm.probeInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-hm.stopCh:
				return
			case <-ticker.C:
				hm.ProbeOnce(ctx)
			}
		}
	}()
}

// Close stops the background probe loop.
func (hm *HealthMonitor) Close() {
	hm.stopOnce.Do(func() {
		close(hm.stopCh)
	})
}

// ProbeOnce runs one probe cycle across all 6 components, evaluates the
// 2-minute down alarm threshold and 2-probe recovery hysteresis, and emits
// HEALTH_ALERT events ONLY on alarm state transitions.
func (hm *HealthMonitor) ProbeOnce(ctx context.Context) NodeHealthReport {
	if ctx == nil {
		ctx = context.Background()
	}

	latency := map[string]int64{}
	probe := func(ctx context.Context, key string, fn ComponentProbeFunc) HealthStatus {
		start := time.Now()
		status := hm.runProbe(ctx, key, fn)
		if fn != nil && status != HealthStatusDisabled {
			latency[key] = time.Since(start).Milliseconds()
		}
		return status
	}
	results := map[string]HealthStatus{
		ComponentDB:          probe(ctx, ComponentDB, hm.probes.DB),
		ComponentRPC:         probe(ctx, ComponentRPC, hm.probes.RPC),
		ComponentLLM:         probe(ctx, ComponentLLM, hm.probes.LLM),
		ComponentPeers:       probe(ctx, ComponentPeers, hm.probes.Peers),
		ComponentChainWorker: probe(ctx, ComponentChainWorker, hm.probes.ChainWorker),
		ComponentListenerLag: probe(ctx, ComponentListenerLag, hm.probes.ListenerLag),
	}

	type transition struct {
		component  string
		status     HealthStatus
		alarmState string // "firing" | "resolved"
		downForMs  int64
	}
	var transitions []transition

	hm.mu.Lock()
	now := hm.nowFunc().UTC()
	hm.lastCheckedAt = now
	hm.latency = latency

	for _, comp := range monitoredComponentOrder {
		st := results[comp]
		tr := hm.trackers[comp]

		switch st {
		case HealthStatusDown:
			tr.consecutiveOK = 0
			tr.current = HealthStatusDown
			if tr.downSince.IsZero() {
				tr.downSince = now
			}
			downDur := now.Sub(tr.downSince)
			if !tr.alarmActive && downDur >= hm.alarmThreshold {
				tr.alarmActive = true
				transitions = append(transitions, transition{
					component:  comp,
					status:     HealthStatusDown,
					alarmState: "firing",
					downForMs:  downDur.Milliseconds(),
				})
			}

		case HealthStatusOK, HealthStatusDisabled:
			if tr.alarmActive {
				tr.consecutiveOK++
				if tr.consecutiveOK >= hm.recoveryHysteresis {
					tr.alarmActive = false
					tr.downSince = time.Time{}
					tr.consecutiveOK = 0
					tr.current = st
					transitions = append(transitions, transition{
						component:  comp,
						status:     st,
						alarmState: "resolved",
					})
				} else {
					// Hysteresis hold: single OK probe after an active alarm
					// keeps the visible status as degraded until the 2nd consecutive
					// OK probe confirms stability (§6 Risk mitigation).
					tr.current = HealthStatusDegraded
				}
			} else {
				tr.downSince = time.Time{}
				tr.consecutiveOK = 0
				tr.current = st
			}

		case HealthStatusDegraded:
			tr.consecutiveOK = 0
			tr.downSince = time.Time{}
			tr.current = HealthStatusDegraded
		}
	}

	report := hm.snapshotLocked()
	hm.mu.Unlock()

	// Emit audit (which also fans out to SSEEventBroker as health.alert) and
	// push notifications outside the lock, ONLY for state transitions.
	for _, t := range transitions {
		if hm.audit != nil {
			hm.audit.RecordAudit(ctx, AuditEvent{
				Timestamp: now.UnixMilli(),
				EventType: AuditEventHealthAlert,
				Actor:     "health_monitor",
				PayloadRefs: map[string]string{
					"component":   t.component,
					"status":      string(t.status),
					"alarm_state": t.alarmState,
				},
			})
		}
		if hm.push != nil {
			hm.push.SendHealthPush(ctx, t.component, t.status, t.alarmState)
		}
	}

	return report
}

func (hm *HealthMonitor) runProbe(ctx context.Context, comp string, fn ComponentProbeFunc) HealthStatus {
	if comp == ComponentLLM && hm.probes.LLMDisabled && fn == nil {
		return HealthStatusDisabled
	}
	if fn == nil {
		return HealthStatusOK
	}
	st := fn(ctx)
	switch st {
	case HealthStatusOK, HealthStatusDegraded, HealthStatusDown, HealthStatusDisabled:
		return st
	default:
		return HealthStatusDown
	}
}

// Snapshot returns the latest NodeHealthReport without running new probes.
func (hm *HealthMonitor) Snapshot() NodeHealthReport {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	return hm.snapshotLocked()
}

func (hm *HealthMonitor) snapshotLocked() NodeHealthReport {
	checked := hm.lastCheckedAt
	if checked.IsZero() {
		checked = hm.nowFunc().UTC()
	}

	var alarms []string
	overall := HealthStatusOK
	for _, comp := range monitoredComponentOrder {
		tr := hm.trackers[comp]
		if tr.alarmActive {
			alarms = append(alarms, comp)
		}
		switch tr.current {
		case HealthStatusDown:
			overall = HealthStatusDown
		case HealthStatusDegraded:
			if overall != HealthStatusDown {
				overall = HealthStatusDegraded
			}
		case HealthStatusDisabled, HealthStatusOK:
			// K-12: disabled (e.g. llm: disabled on a pure requester node) is a
			// valid healthy state and never degrades overall node health.
		}
	}

	return NodeHealthReport{
		Status:       overall,
		Version:      NodeVersion,
		DB:           hm.trackers[ComponentDB].current,
		RPC:          hm.trackers[ComponentRPC].current,
		LLM:          hm.trackers[ComponentLLM].current,
		Peers:        hm.trackers[ComponentPeers].current,
		ChainWorker:  hm.trackers[ComponentChainWorker].current,
		ListenerLag:  hm.trackers[ComponentListenerLag].current,
		ActiveAlarms: alarms,
		CheckedAt:    checked.UnixMilli(),
	}
}

// ServeHTTP serves GET /health and GET /api/v1/health.
func (hm *HealthMonitor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, hm.Snapshot())
}

// Latencies is included only in the authenticated node overview.
func (hm *HealthMonitor) Latencies() map[string]int64 {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	out := make(map[string]int64, len(hm.latency))
	for k, v := range hm.latency {
		out[k] = v
	}
	return out
}
