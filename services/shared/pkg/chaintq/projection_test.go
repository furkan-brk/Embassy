package chaintq

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// projectionDBs: migrated sqlite always, plus a fresh Postgres schema when
// EMBASSY_PG_DSN is set (same convention as embassydb's tests).
func projectionDBs(t *testing.T) map[string]*gorm.DB {
	t.Helper()
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	out := map[string]*gorm.DB{}
	lite, err := gorm.Open(sqlite.Open("file::memory:?_pragma=foreign_keys(1)"), cfg)
	require.NoError(t, err)
	sqlDB, _ := lite.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	out["sqlite"] = lite
	if dsn := os.Getenv("EMBASSY_PG_DSN"); dsn != "" {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		schema := "chaintq_test_" + hex.EncodeToString(b)
		admin, err := gorm.Open(postgres.Open(dsn), cfg)
		require.NoError(t, err)
		require.NoError(t, admin.Exec("CREATE SCHEMA "+schema).Error)
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		pg, err := gorm.Open(postgres.Open(dsn+sep+"search_path="+schema), cfg)
		require.NoError(t, err)
		t.Cleanup(func() {
			if d, err := pg.DB(); err == nil {
				d.Close()
			}
			admin.Exec("DROP SCHEMA " + schema + " CASCADE")
			if d, err := admin.DB(); err == nil {
				d.Close()
			}
		})
		out["postgres"] = pg
	}
	for name, db := range out {
		_, err := embassydb.Migrate(context.Background(), db)
		require.NoError(t, err, name)
	}
	return out
}

var (
	regAddr = common.HexToAddress("0x00000000000000000000000000000000000000e1")
	agrAddr = common.HexToAddress("0x00000000000000000000000000000000000000e3")
	nodeA   = common.HexToAddress("0x1111111111111111111111111111111111111111")
	nodeB   = common.HexToAddress("0x2222222222222222222222222222222222222222")
	ownerA  = common.HexToAddress("0x3333333333333333333333333333333333333333")
	offA    = common.HexToAddress("0x4444444444444444444444444444444444444444")
	offB    = common.HexToAddress("0x5555555555555555555555555555555555555555")
)

// mkLog builds a log of event name on contract with indexed topics and packed data.
type logMaker struct {
	t   *testing.T
	seq uint
}

func (m *logMaker) log(contract common.Address, parsed abi.ABI, name string, block uint64, topics []common.Hash, data ...interface{}) types.Log {
	ev := parsed.Events[name]
	packed, err := ev.Inputs.NonIndexed().Pack(data...)
	require.NoError(m.t, err)
	m.seq++
	return types.Log{Address: contract, Topics: append([]common.Hash{ev.ID}, topics...), Data: packed,
		BlockNumber: block, Index: m.seq, TxHash: crypto.Keccak256Hash([]byte{byte(m.seq), byte(block)})}
}

func at(a common.Address) common.Hash { return common.BytesToHash(a.Bytes()) }

func mustABI(t *testing.T, j string) abi.ABI {
	t.Helper()
	a, err := abi.JSON(strings.NewReader(j))
	require.NoError(t, err)
	return a
}

// The event ABIs (copied from the contracts; the chain package keeps its own private).
const registryEventsABI = `[
 {"type":"event","name":"NodeOwnerBound","inputs":[{"type":"address","name":"node","indexed":true},{"type":"address","name":"owner","indexed":true}]},
 {"type":"event","name":"OfficerSet","inputs":[{"type":"address","name":"node","indexed":true},{"type":"address","name":"officer","indexed":true},{"type":"bool","name":"active"},{"type":"uint256","name":"nonce"}]},
 {"type":"event","name":"NodeFrozen","inputs":[{"type":"address","name":"node","indexed":true},{"type":"address","name":"owner","indexed":true}]}
]`

const agreementEventsABI = `[
 {"type":"event","name":"AgreementProposed","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"bytes32","name":"templateHash"},{"type":"bytes32","name":"termsHash"},{"type":"uint64","name":"validUntil"},{"type":"uint32","name":"maxRuns"},{"type":"address","name":"officer"}]},
 {"type":"event","name":"AgreementAccepted","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"address","name":"officer"}]},
 {"type":"event","name":"AgreementCancelled","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"by","indexed":true},{"type":"address","name":"officer"}]},
 {"type":"event","name":"AgreementFulfilled","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"uint32","name":"confirmed"}]},
 {"type":"event","name":"ReportAnchored","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"bytes32","name":"contentHash"},{"type":"address","name":"officer"}]},
 {"type":"event","name":"ReceiptConfirmed","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"uint32","name":"confirmed"}]},
 {"type":"event","name":"ReportDisputed","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"bytes32","name":"computedHash"}]},
 {"type":"event","name":"ReportManuallyDisputed","inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"address","name":"officer"},{"type":"bytes32","name":"reasonHash"}]},
 {"type":"event","name":"AuditHeadAnchored","inputs":[{"type":"address","name":"node","indexed":true},{"type":"uint64","name":"index"},{"type":"bytes32","name":"headHash"}]}
]`

func TestProjection_TopicsMatchChainPackage(t *testing.T) {
	reg, agr := mustABI(t, registryEventsABI), mustABI(t, agreementEventsABI)
	require.Equal(t, chain.TopicOfficerSet, reg.Events["OfficerSet"].ID)
	require.Equal(t, chain.TopicNodeFrozen, reg.Events["NodeFrozen"].ID)
	require.Equal(t, chain.TopicAgreementProposed, agr.Events["AgreementProposed"].ID)
	require.Equal(t, chain.TopicReceiptConfirmed, agr.Events["ReceiptConfirmed"].ID)
	p := &Projector{Registry: regAddr, Agreements: agrAddr}
	require.Equal(t, []common.Address{regAddr, agrAddr}, p.Addresses())
	require.Equal(t, chain.TopicReportManuallyDisputed, agr.Events["ReportManuallyDisputed"].ID)
	require.Len(t, p.Topics(), 18)
}

func TestGovernanceNotificationsAfterLocalProjection(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			reg := mustABI(t, registryEventsABI)
			m := &logMaker{t: t}
			var changes []string
			p := Projector{DB: db, ChainID: 10143, Registry: regAddr, Self: nodeA,
				OnGovernance: func(_ context.Context, event, hash string) {
					require.NotEmpty(t, hash)
					changes = append(changes, event)
				}}
			for _, l := range []types.Log{
				m.log(regAddr, reg, "OfficerSet", 10, []common.Hash{at(nodeB), at(offB)}, true, big.NewInt(1)),
				m.log(regAddr, reg, "OfficerSet", 11, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1)),
				m.log(regAddr, reg, "OfficerSet", 12, []common.Hash{at(nodeA), at(offA)}, false, big.NewInt(2)),
				m.log(regAddr, reg, "NodeFrozen", 13, []common.Hash{at(nodeA), at(ownerA)}),
			} {
				require.NoError(t, p.Handle(context.Background(), l))
				require.NoError(t, p.Handle(context.Background(), l))
			}
			require.Equal(t, []string{"OfficerSet", "OfficerSet", "NodeFrozen"}, changes)
		})
	}
}

func TestProjection_FullLifecycleExactlyOnce(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			reg, agr := mustABI(t, registryEventsABI), mustABI(t, agreementEventsABI)
			m := &logMaker{t: t}
			bus := NewEventBus(64)
			ch, cancel := bus.Subscribe(context.Background(), embassyports.EventFilter{})
			defer cancel()
			roleChanges := 0
			p := &Projector{DB: db, ChainID: 10143, Registry: regAddr, Agreements: agrAddr, Bus: bus,
				OnRoles: func() { roleChanges++ }}
			ctx := context.Background()

			id := crypto.Keccak256Hash([]byte("agreement"))
			rid := crypto.Keccak256Hash([]byte("report"))
			rid2 := crypto.Keccak256Hash([]byte("report-2"))
			ch1 := crypto.Keccak256Hash([]byte("content"))
			reason := crypto.Keccak256Hash([]byte("reason"))
			logs := []types.Log{
				m.log(regAddr, reg, "NodeOwnerBound", 10, []common.Hash{at(nodeA), at(ownerA)}),
				m.log(regAddr, reg, "OfficerSet", 11, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1)),
				m.log(agrAddr, agr, "AgreementProposed", 12, []common.Hash{id, at(nodeA), at(nodeB)},
					crypto.Keccak256Hash([]byte("tpl")), crypto.Keccak256Hash([]byte("terms")), uint64(5000), uint32(2), offA),
				m.log(agrAddr, agr, "AgreementAccepted", 13, []common.Hash{id, at(nodeB)}, offB),
				m.log(agrAddr, agr, "ReportAnchored", 14, []common.Hash{id, rid, at(nodeB)}, ch1, offB),
				m.log(agrAddr, agr, "ReceiptConfirmed", 15, []common.Hash{id, rid, at(nodeA)}, uint32(1)),
				m.log(agrAddr, agr, "ReportAnchored", 16, []common.Hash{id, rid2, at(nodeB)}, ch1, offB),
				m.log(agrAddr, agr, "ReportDisputed", 17, []common.Hash{id, rid2, at(nodeA)}, crypto.Keccak256Hash([]byte("x"))),
				m.log(agrAddr, agr, "ReportManuallyDisputed", 18, []common.Hash{id, rid, at(nodeA)}, offA, reason),
			}
			for _, l := range logs {
				require.NoError(t, p.Handle(ctx, l))
			}
			cp, err := bus.GetCheckpoint(ctx)
			require.NoError(t, err)
			require.EqualValues(t, 18, cp, "GetCheckpoint is the highest published block")
			// Replay the whole window (a crash between handler and checkpoint): nothing changes.
			for _, l := range logs {
				require.NoError(t, p.Handle(ctx, l))
			}

			var owner string
			db.Raw(`SELECT owner_addr FROM embassy_chain_node_owners WHERE node_addr = ?`, addr(nodeA)).Scan(&owner)
			require.Equal(t, addr(ownerA), owner)
			var active bool
			db.Raw(`SELECT active FROM embassy_chain_officers WHERE node_addr = ? AND officer_addr = ?`, addr(nodeA), addr(offA)).Scan(&active)
			require.True(t, active)

			var a struct {
				Status, ProposerOfficer, DecisionOfficer, ProposeTx, DecisionTx string
				Confirmed, MaxRuns                                              int
				ValidUntil                                                      int64
			}
			db.Raw(`SELECT status, proposer_officer, decision_officer, propose_tx, decision_tx, confirmed, max_runs, valid_until
				FROM embassy_chain_agreements WHERE agreement_id = ?`, h32(id)).Scan(&a)
			require.Equal(t, "active", a.Status)
			require.Equal(t, addr(offA), a.ProposerOfficer)
			require.Equal(t, addr(offB), a.DecisionOfficer)
			require.Equal(t, 1, a.Confirmed, "confirmed counted once despite the replay")
			require.Equal(t, 2, a.MaxRuns)
			require.Equal(t, int64(5000), a.ValidUntil)
			require.NotEmpty(t, a.ProposeTx)
			require.NotEmpty(t, a.DecisionTx)

			var states []string
			db.Raw(`SELECT state FROM embassy_chain_anchors WHERE agreement_id = ? ORDER BY block_number`, h32(id)).Scan(&states)
			require.Equal(t, []string{"confirmed", "disputed"}, states)

			var dispute struct{ Officer, ReasonHash, TxHash string }
			require.NoError(t, db.Raw(`SELECT officer, reason_hash, tx_hash FROM embassy_manual_disputes
				WHERE agreement_id = ? AND report_id = ?`, h32(id), h32(rid)).Scan(&dispute).Error)
			require.Equal(t, addr(offA), dispute.Officer)
			require.Equal(t, h32(reason), dispute.ReasonHash)
			require.NotEmpty(t, dispute.TxHash)

			var n int64
			db.Raw(`SELECT COUNT(*) FROM embassy_chain_events`).Scan(&n)
			require.Equal(t, int64(len(logs)), n)

			// The bus saw each event exactly once, in order, after commit.
			require.Equal(t, 2, roleChanges)
			var got []string
			for i := 0; i < len(logs); i++ {
				select {
				case ev := <-ch:
					got = append(got, ev.Event)
					require.Equal(t, uint64(10143), ev.ChainID)
				case <-time.After(time.Second):
					t.Fatalf("missing event %d", i)
				}
			}
			require.Equal(t, []string{"NodeOwnerBound", "OfficerSet", "AgreementProposed", "AgreementAccepted",
				"ReportAnchored", "ReceiptConfirmed", "ReportAnchored", "ReportDisputed", "ReportManuallyDisputed"}, got)
			select {
			case ev := <-ch:
				t.Fatalf("replay published %s again", ev.Event)
			default:
			}
		})
	}
}

// Late or out-of-order delivery never rolls state back; an Accepted whose
// proposal predates the start block still creates a row.
func TestProjection_OrderingGuardAndPartialHistory(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			reg, agr := mustABI(t, registryEventsABI), mustABI(t, agreementEventsABI)
			m := &logMaker{t: t}
			p := &Projector{DB: db, ChainID: 1, Registry: regAddr, Agreements: agrAddr}
			ctx := context.Background()

			on := m.log(regAddr, reg, "OfficerSet", 20, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1))
			off := m.log(regAddr, reg, "OfficerSet", 21, []common.Hash{at(nodeA), at(offA)}, false, big.NewInt(2))
			require.NoError(t, p.Handle(ctx, off))
			require.NoError(t, p.Handle(ctx, on)) // older event arrives later
			var active bool
			db.Raw(`SELECT active FROM embassy_chain_officers WHERE officer_addr = ?`, addr(offA)).Scan(&active)
			require.False(t, active, "an older OfficerSet must not re-activate a revoked officer")

			id := crypto.Keccak256Hash([]byte("old"))
			require.NoError(t, p.Handle(ctx, m.log(agrAddr, agr, "AgreementAccepted", 30, []common.Hash{id, at(nodeB)}, offB)))
			require.NoError(t, p.Handle(ctx, m.log(agrAddr, agr, "AgreementFulfilled", 31, []common.Hash{id}, uint32(3))))
			require.NoError(t, p.Handle(ctx, m.log(agrAddr, agr, "AgreementCancelled", 29, []common.Hash{id, at(nodeA)}, offA)))
			var st string
			db.Raw(`SELECT status FROM embassy_chain_agreements WHERE agreement_id = ?`, h32(id)).Scan(&st)
			require.Equal(t, "fulfilled", st)

			require.NoError(t, p.Handle(ctx, m.log(regAddr, reg, "NodeFrozen", 40, []common.Hash{at(nodeB), at(ownerA)})))
			var frozen bool
			db.Raw(`SELECT frozen FROM embassy_chain_node_owners WHERE node_addr = ?`, addr(nodeB)).Scan(&frozen)
			require.True(t, frozen)
		})
	}
}

func TestProjection_DropsForeignAndMalformedLogs(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			reg := mustABI(t, registryEventsABI)
			m := &logMaker{t: t}
			p := &Projector{DB: db, ChainID: 1, Registry: regAddr, Agreements: agrAddr}
			ctx := context.Background()
			foreign := m.log(common.HexToAddress("0xbad"), reg, "OfficerSet", 1, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1))
			require.NoError(t, p.Handle(ctx, foreign))
			bad := m.log(regAddr, reg, "OfficerSet", 1, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1))
			bad.Topics[2][0] = 1 // not an address
			require.NoError(t, p.Handle(ctx, bad))
			removed := m.log(regAddr, reg, "OfficerSet", 1, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1))
			removed.Removed = true
			require.NoError(t, p.Handle(ctx, removed))
			var n int64
			db.Raw(`SELECT COUNT(*) FROM embassy_chain_events`).Scan(&n)
			require.Zero(t, n)
		})
	}
}

func TestProjection_AuditHeadMirrorsOwnEntriesOnly(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			agr := mustABI(t, agreementEventsABI)
			m := &logMaker{t: t}
			p := &Projector{DB: db, ChainID: 1, Agreements: agrAddr, Self: nodeA}
			ctx := context.Background()
			require.NoError(t, db.Exec(`INSERT INTO embassy_audit_entries (idx, ts, event_type, actor, payload_refs, payload_hash,
				prev_hash, entry_hash) VALUES (7, 1, 'x', 'y', '{}', 'p', 'q', 'e7')`).Error)
			head := crypto.Keccak256Hash([]byte("head"))
			require.NoError(t, p.Handle(ctx, m.log(agrAddr, agr, "AuditHeadAnchored", 1, []common.Hash{at(nodeA)}, uint64(7), head)))
			require.NoError(t, p.Handle(ctx, m.log(agrAddr, agr, "AuditHeadAnchored", 2, []common.Hash{at(nodeA)}, uint64(9), head))) // no entry 9
			require.NoError(t, p.Handle(ctx, m.log(agrAddr, agr, "AuditHeadAnchored", 3, []common.Hash{at(nodeB)}, uint64(7), head))) // not us
			var rows []struct {
				Idx      int64
				HeadHash string
			}
			db.Raw(`SELECT idx, head_hash FROM embassy_audit_anchors`).Scan(&rows)
			require.Len(t, rows, 1)
			require.Equal(t, int64(7), rows[0].Idx)
			require.Equal(t, h32(head), rows[0].HeadHash)
		})
	}
}

func TestEventPayload_IsReadableJSON(t *testing.T) {
	ev := &chain.OfficerSetEvent{Node: nodeA, Officer: offA, Active: true, Nonce: big.NewInt(4)}
	b, err := json.Marshal(eventPayload(ev))
	require.NoError(t, err)
	require.JSONEq(t, `{"node":"`+addr(nodeA)+`","officer":"`+addr(offA)+`","active":true,"nonce":"4"}`, string(b))
	require.Equal(t, "OfficerSet", eventName(ev))
	require.Equal(t, "AgreementRejected", eventName(&chain.AgreementDecisionEvent{Name: "AgreementRejected"}))
}

func TestEventBus_FilterDropAndCancel(t *testing.T) {
	bus := NewEventBus(1)
	ctx, stop := context.WithCancel(context.Background())
	all, cancelAll := bus.Subscribe(context.Background(), embassyports.EventFilter{})
	only, _ := bus.Subscribe(ctx, embassyports.EventFilter{Events: []string{"officerset"}})
	bus.Publish(embassyports.ChainEvent{Event: "OfficerSet"})
	bus.Publish(embassyports.ChainEvent{Event: "AgreementAccepted"}) // `all` is full → dropped
	require.Equal(t, "OfficerSet", (<-all).Event)
	require.Equal(t, "OfficerSet", (<-only).Event)
	require.Equal(t, int64(1), bus.Dropped())
	cancelAll()
	cancelAll() // idempotent
	_, open := <-all
	require.False(t, open)
	stop()
	require.Eventually(t, func() bool {
		select {
		case _, open := <-only:
			return !open
		default:
			return false
		}
	}, time.Second, 5*time.Millisecond)
	bus.Publish(embassyports.ChainEvent{Event: "OfficerSet"}) // no subscribers: no panic
}

func TestEventBus_CheckpointSource(t *testing.T) {
	bus := NewEventBus(1)
	bus.Checkpoint = func(context.Context) (uint64, error) { return 42, nil }
	bus.Publish(embassyports.ChainEvent{BlockNumber: 7})
	cp, err := bus.GetCheckpoint(context.Background())
	require.NoError(t, err)
	require.EqualValues(t, 42, cp, "a configured source wins over the in-process high-water mark")
}

// EPIC 2 §4.6: this node's OfficerSet events mirror into
// embassy_officers_and_roles (chain-owned rows); other nodes' officers and
// local admin rows are left alone, and a replay changes nothing.
func TestProjection_OfficerSetMirrorsRoleTable(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			reg := mustABI(t, registryEventsABI)
			m := &logMaker{t: t}
			p := &Projector{DB: db, ChainID: 1, Registry: regAddr, Self: nodeA}
			ctx := context.Background()
			// offB is a local admin on this node; the chain must not turn it into an officer.
			require.NoError(t, db.Exec(`INSERT INTO embassy_officers_and_roles (wallet_addr, role, created_at) VALUES (?, 'admin', 1)`,
				addr(offB)).Error)
			logs := []types.Log{
				m.log(regAddr, reg, "OfficerSet", 1, []common.Hash{at(nodeA), at(offA)}, true, big.NewInt(1)),
				m.log(regAddr, reg, "OfficerSet", 2, []common.Hash{at(nodeB), at(ownerA)}, true, big.NewInt(1)), // other node
				m.log(regAddr, reg, "OfficerSet", 3, []common.Hash{at(nodeA), at(offB)}, true, big.NewInt(2)),
				m.log(regAddr, reg, "OfficerSet", 4, []common.Hash{at(nodeA), at(offA)}, false, big.NewInt(3)),
			}
			for _, l := range append(logs, logs...) {
				require.NoError(t, p.Handle(ctx, l))
			}
			type roleRow struct {
				WalletAddr  string
				Role        string
				ChainSynced bool
				ChainActive bool
			}
			var rows []roleRow
			require.NoError(t, db.Raw(`SELECT wallet_addr, role, chain_synced, chain_active FROM embassy_officers_and_roles
				ORDER BY wallet_addr`).Scan(&rows).Error)
			require.Equal(t, []roleRow{
				{WalletAddr: addr(offA), Role: "officer", ChainSynced: true, ChainActive: false},
				{WalletAddr: addr(offB), Role: "admin"},
			}, rows)
		})
	}
}
