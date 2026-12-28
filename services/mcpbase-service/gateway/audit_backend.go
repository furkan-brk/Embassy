// Connects the panel's audit recorder to the hash-chained log in embassydb.

package gateway

import (
	"context"
	"log"
	"strings"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Persistent audit (F-STO-06, F-GW-05): with a backend the recorder stops
// keeping events in memory and becomes a front for the node's hash-chained
// log (embassydb.AuditLog). Event indexes are the chain's indexes, so the SSE
// Last-Event-ID replay survives a restart.

// AuditBackend is the part of the hash-chained log the recorder needs.
type AuditBackend interface {
	Append(ctx context.Context, rec embassyports.AuditRecord) (embassyports.AuditEntry, error)
	After(ctx context.Context, after int64, limit int) ([]embassyports.AuditEntry, error)
	Query(ctx context.Context, q embassyports.AuditFilter) ([]embassyports.AuditEntry, error)
}

// AuditIntegrity verifies the chain and produces signed exports (F-STO-07/09).
// The node binds it to the log, the keyring signer and the chain reader.
type AuditIntegrity interface {
	Verify(ctx context.Context, fromIdx, toIdx int64) (embassyports.IntegrityReport, error)
	// ChainCheck compares the newest anchor with EmbassyAgreements.lastAuditHead;
	// ok=false when the node has no chain configured.
	ChainCheck(ctx context.Context) (result any, match bool, ok bool, err error)
	ExportSigned(ctx context.Context, q embassyports.AuditFilter, format string) (any, error)
}

// AuditEventCrossChecker is an optional extension of AuditIntegrity that
// cross-checks local audit entries against finalized on-chain events (FR-U4).
type AuditEventCrossChecker interface {
	EventCrossCheck(ctx context.Context) (result embassydb.EventCrossCheck, configured bool, err error)
}

// replayLimit bounds one SSE replay / dashboard list read.
const replayLimit = 10_000

func toEvent(e embassyports.AuditEntry) AuditEvent {
	return AuditEvent{Idx: e.Idx, Timestamp: e.Ts, EventType: e.EventType, Actor: e.Actor, PayloadRefs: e.PayloadRefs}
}

// UseBackend switches the recorder to the persistent log. Call it before
// the recorder is used.
func (m *MemoryAuditRecorder) UseBackend(b AuditBackend) {
	m.mu.Lock()
	m.backend = b
	m.mu.Unlock()
}

// Backend returns the persistent log (nil = in-memory recorder).
func (m *MemoryAuditRecorder) Backend() AuditBackend {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.backend
}

// recordPersistent appends ev to the backend and fans it out. A failed
// append is logged loudly and NOT kept in memory: a second index space would
// make the dashboard and the chain disagree.
func (m *MemoryAuditRecorder) recordPersistent(ctx context.Context, b AuditBackend, ev AuditEvent) {
	actor := strings.TrimSpace(ev.Actor)
	if actor == "" {
		actor = "system"
	}
	if ctx == nil {
		ctx = context.Background()
	}
	e, err := b.Append(context.WithoutCancel(ctx), embassyports.AuditRecord{EventType: ev.EventType, Actor: actor, PayloadRefs: ev.PayloadRefs})
	if err != nil {
		log.Printf("[audit] PERSIST FAILED event=%s actor=%s: %v", ev.EventType, actor, err)
		return
	}
	out := toEvent(e)
	m.mu.Lock()
	for ch := range m.subs {
		select {
		case ch <- out:
		default:
		}
	}
	m.mu.Unlock()
}
