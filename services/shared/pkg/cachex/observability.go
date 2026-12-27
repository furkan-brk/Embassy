// Cache hit, miss and latency counters.

package cachex

import (
	"encoding/json"
	"expvar"
	"sync"
	"time"
)

// Metric names are intentionally stable: deployments can scrape expvar without
// depending on a third-party metrics client. Namespace is the only label.
const (
	metricL1Hits                = "cachex_l1_hits_total"
	metricL2Hits                = "cachex_l2_hits_total"
	metricMisses                = "cachex_misses_total"
	metricOriginLoads           = "cachex_origin_loads_total"
	metricSets                  = "cachex_sets_total"
	metricBusts                 = "cachex_busts_total"
	metricRedisReadErrors       = "cachex_redis_read_errors_total"
	metricRedisWriteErrors      = "cachex_redis_write_errors_total"
	metricRedisPubSubErrors     = "cachex_redis_pubsub_errors_total"
	metricSubscriberReconnects  = "cachex_subscriber_reconnects_total"
	metricGenerationResyncs     = "cachex_generation_resyncs_total"
	metricSingleflightWaits     = "cachex_singleflight_waits_total"
	metricSingleflightCoalesced = "cachex_singleflight_coalesced_total"
	metricBypasses              = "cachex_bypasses_total"
	metricL1Latency             = "cachex_l1_lookup_duration_ms"
	metricL2Latency             = "cachex_l2_lookup_duration_ms"
	metricOriginLatency         = "cachex_origin_load_duration_ms"
	metricBustLatency           = "cachex_bust_duration_ms"
	metricSSEActive             = "cachex_sse_active_connections"
	metricSSEOpened             = "cachex_sse_opened_total"
	metricSSEClosed             = "cachex_sse_closed_total"
	metricSSESent               = "cachex_sse_sent_invalidation_events_total"
	metricSSEDropped            = "cachex_sse_dropped_events_total"
	metricSSEReconnectSnapshot  = "cachex_sse_reconnect_snapshot_events_total"
	metricTicketCreated         = "cachex_sse_ticket_created_total"
	metricTicketRejected        = "cachex_sse_ticket_rejected_total"
)

var allowedMetricNamespaces = map[string]struct{}{
	"agents": {}, "trending": {}, "categories": {}, "similar": {},
	"guilds": {}, "mcpbridge-toolsets": {}, "gateway-seo": {},
	"workspace-missions": {}, "workspace-workflows": {},
	"workspace-mission-similar": {}, "workspace-workflow-similar": {},
	"embedding-cache": {},
	"gateway":         {}, "all": {}, "other": {},
}

type latencySnapshot struct {
	Count uint64  `json:"count"`
	SumMS float64 `json:"sum_ms"`
	MaxMS float64 `json:"max_ms"`
}

// MetricSnapshot is intended for tests and for an eventual exporter adapter.
// It contains no cache keys, request paths, wallets, or user identifiers.
type MetricSnapshot struct {
	Counters  map[string]map[string]uint64
	Latencies map[string]map[string]latencySnapshot
	Gauges    map[string]map[string]int64
}

type cacheMetrics struct {
	mu        sync.RWMutex
	counters  map[string]map[string]uint64
	latencies map[string]map[string]latencySnapshot
	gauges    map[string]map[string]int64
}

var metrics = &cacheMetrics{
	counters:  make(map[string]map[string]uint64),
	latencies: make(map[string]map[string]latencySnapshot),
	gauges:    make(map[string]map[string]int64),
}

func init() {
	m := metrics
	for _, name := range []string{metricL1Hits, metricL2Hits, metricMisses, metricOriginLoads, metricSets, metricBusts, metricRedisReadErrors, metricRedisWriteErrors, metricRedisPubSubErrors, metricSubscriberReconnects, metricGenerationResyncs, metricSingleflightWaits, metricSingleflightCoalesced, metricBypasses, metricSSEOpened, metricSSEClosed, metricSSESent, metricSSEDropped, metricSSEReconnectSnapshot, metricTicketCreated, metricTicketRejected} {
		metricName := name
		expvar.Publish(metricName, expvar.Func(func() any { return m.counterView(metricName) }))
	}
	for _, name := range []string{metricL1Latency, metricL2Latency, metricOriginLatency, metricBustLatency} {
		metricName := name
		expvar.Publish(metricName, expvar.Func(func() any { return m.latencyView(metricName) }))
	}
	expvar.Publish(metricSSEActive, expvar.Func(func() any { return metrics.gaugeView(metricSSEActive) }))
}

func metricNamespace(namespace string) string {
	if _, ok := allowedMetricNamespaces[namespace]; ok {
		return namespace
	}
	return "other"
}

func (m *cacheMetrics) inc(name, namespace string) {
	namespace = metricNamespace(namespace)
	m.mu.Lock()
	if m.counters[name] == nil {
		m.counters[name] = make(map[string]uint64)
	}
	m.counters[name][namespace]++
	m.mu.Unlock()
}

func (m *cacheMetrics) observe(name, namespace string, d time.Duration) {
	namespace = metricNamespace(namespace)
	ms := float64(d) / float64(time.Millisecond)
	m.mu.Lock()
	if m.latencies[name] == nil {
		m.latencies[name] = make(map[string]latencySnapshot)
	}
	v := m.latencies[name][namespace]
	v.Count++
	v.SumMS += ms
	if ms > v.MaxMS {
		v.MaxMS = ms
	}
	m.latencies[name][namespace] = v
	m.mu.Unlock()
}

func (m *cacheMetrics) counterView(name string) map[string]uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]uint64, len(m.counters[name]))
	for namespace, count := range m.counters[name] {
		result[namespace] = count
	}
	return result
}

func (m *cacheMetrics) latencyView(name string) map[string]latencySnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]latencySnapshot, len(m.latencies[name]))
	for namespace, value := range m.latencies[name] {
		result[namespace] = value
	}
	return result
}

func (m *cacheMetrics) gaugeView(name string) map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]int64, len(m.gauges[name]))
	for namespace, value := range m.gauges[name] {
		result[namespace] = value
	}
	return result
}

// Snapshot returns a consistent copy of all cache instrumentation.
func Snapshot() MetricSnapshot {
	metrics.mu.RLock()
	defer metrics.mu.RUnlock()
	result := MetricSnapshot{Counters: make(map[string]map[string]uint64), Latencies: make(map[string]map[string]latencySnapshot)}
	for name, values := range metrics.counters {
		result.Counters[name] = make(map[string]uint64, len(values))
		for namespace, count := range values {
			result.Counters[name][namespace] = count
		}
	}
	for name, values := range metrics.latencies {
		result.Latencies[name] = make(map[string]latencySnapshot, len(values))
		for namespace, value := range values {
			result.Latencies[name][namespace] = value
		}
	}
	result.Gauges = make(map[string]map[string]int64)
	for name, values := range metrics.gauges {
		result.Gauges[name] = make(map[string]int64, len(values))
		for namespace, value := range values {
			result.Gauges[name][namespace] = value
		}
	}
	return result
}

// ResetForTest clears process-local instrumentation. Production code should
// never call this.
func ResetForTest() {
	metrics.mu.Lock()
	metrics.counters = make(map[string]map[string]uint64)
	metrics.latencies = make(map[string]map[string]latencySnapshot)
	metrics.gauges = make(map[string]map[string]int64)
	metrics.mu.Unlock()
}

func recordCounter(name, namespace string) { metrics.inc(name, namespace) }
func recordLatency(name, namespace string, started time.Time) {
	metrics.observe(name, namespace, time.Since(started))
}

func (m MetricSnapshot) MarshalJSON() ([]byte, error) {
	type snapshot struct {
		Counters  map[string]map[string]uint64          `json:"counters"`
		Latencies map[string]map[string]latencySnapshot `json:"latencies"`
		Gauges    map[string]map[string]int64           `json:"gauges"`
	}
	return json.Marshal(snapshot{Counters: m.Counters, Latencies: m.Latencies, Gauges: m.Gauges})
}

// RecordBypass records a deliberate cache bypass, for example a gateway
// request outside the public-response allowlist.
func RecordBypass(namespace string) { recordCounter(metricBypasses, namespace) }

func RecordSSEOpened() { recordCounter(metricSSEOpened, "all"); changeGauge(metricSSEActive, "all", 1) }
func RecordSSEClosed() {
	recordCounter(metricSSEClosed, "all")
	changeGauge(metricSSEActive, "all", -1)
}
func RecordSSESent()              { recordCounter(metricSSESent, "all") }
func RecordSSEDropped()           { recordCounter(metricSSEDropped, "all") }
func RecordSSEReconnectSnapshot() { recordCounter(metricSSEReconnectSnapshot, "all") }
func RecordSSETicketCreated()     { recordCounter(metricTicketCreated, "all") }
func RecordSSETicketRejected()    { recordCounter(metricTicketRejected, "all") }

func changeGauge(name, namespace string, delta int64) {
	namespace = metricNamespace(namespace)
	metrics.mu.Lock()
	if metrics.gauges[name] == nil {
		metrics.gauges[name] = make(map[string]int64)
	}
	metrics.gauges[name][namespace] += delta
	metrics.mu.Unlock()
}
