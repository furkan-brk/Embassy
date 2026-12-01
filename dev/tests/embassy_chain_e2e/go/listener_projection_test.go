package embassy_chain_e2e_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestHardhat_Listener_RegistryV2FinalizedProjections(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "chn04-01-a")
	nodeB := setupRegisteredNode(t, cfg, "chn04-01-b")
	dFrz, err := nodeA.Reg.FreezeDigest(ctx, nodeB.OpAddr, far)
	require.NoError(t, err)
	_, err = nodeA.Reg.FreezeNode(ctx, nodeB.OpAddr, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, nodeB.Owner, dFrz)})
	require.NoError(t, err)

	p := &chaintq.Projector{
		DB:         db,
		ChainID:    uint64(e2eChainID),
		Registry:   common.HexToAddress(cfg.Registry),
		Agreements: common.HexToAddress(cfg.Agreements),
	}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name:       "t1-chn04-01",
		Addresses:  p.Addresses(),
		Topics:     p.Topics(),
		StartBlock: startBlock + 1,
		Handler:    p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	var frozenA, frozenB bool
	var ownerA, ownerB string
	require.NoError(t, db.Raw(`SELECT owner_addr, frozen FROM embassy_chain_node_owners WHERE node_addr = ?`, addrLower(nodeA.OpAddr)).Row().Scan(&ownerA, &frozenA))
	require.NoError(t, db.Raw(`SELECT owner_addr, frozen FROM embassy_chain_node_owners WHERE node_addr = ?`, addrLower(nodeB.OpAddr)).Row().Scan(&ownerB, &frozenB))
	require.Equal(t, addrLower(crypto.PubkeyToAddress(nodeA.Owner.PublicKey)), ownerA)
	require.False(t, frozenA)
	require.Equal(t, addrLower(crypto.PubkeyToAddress(nodeB.Owner.PublicKey)), ownerB)
	require.True(t, frozenB)

	var activeOffA bool
	require.NoError(t, db.Raw(`SELECT active FROM embassy_chain_officers WHERE node_addr = ? AND officer_addr = ?`,
		addrLower(nodeA.OpAddr), addrLower(nodeA.OffAddr)).Scan(&activeOffA).Error)
	require.True(t, activeOffA)

	var eventCount int64
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM embassy_chain_events WHERE block_number > ?`, startBlock).Scan(&eventCount).Error)
	require.GreaterOrEqual(t, eventCount, int64(5))
}

func TestHardhat_Listener_AgreementsLifecycleProjection(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "chn04-02-a")
	nodeB := setupRegisteredNode(t, cfg, "chn04-02-b")
	agID := uniqueHash("chn04-02-ag")
	repID := uniqueHash("chn04-02-rep")
	ch := uniqueHash("chn04-02-ch")
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400

	prop := eip712.Proposal{
		AgreementID: agID, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 1, Deadline: far,
	}
	_, err = nodeA.Agr.Propose(ctx, prop, signProposal(t, nodeA.Agr, nodeA.OffKey, prop))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, prop.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)
	_, err = nodeB.Agr.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, nodeB.Agr, nodeB.OffKey, agID, repID, ch))
	require.NoError(t, err)
	_, err = nodeA.Agr.ConfirmReceipt(ctx, agID, repID)
	require.NoError(t, err)

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements)}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t1-chn04-02", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	var agRow struct {
		Status          string
		Confirmed       int
		ProposerOfficer string
		DecisionOfficer string
		ProposeTx       string
		DecisionTx      string
	}
	require.NoError(t, db.Raw(`SELECT status, confirmed, proposer_officer, decision_officer, propose_tx, decision_tx FROM embassy_chain_agreements WHERE agreement_id = ?`,
		hexNo0x32(agID)).Scan(&agRow).Error)
	require.Equal(t, "fulfilled", agRow.Status)
	require.Equal(t, 1, agRow.Confirmed)
	require.Equal(t, addrLower(nodeA.OffAddr), agRow.ProposerOfficer)
	require.Equal(t, addrLower(nodeB.OffAddr), agRow.DecisionOfficer)
	require.NotEmpty(t, agRow.ProposeTx)
	require.NotEmpty(t, agRow.DecisionTx)

	var anchorState string
	require.NoError(t, db.Raw(`SELECT state FROM embassy_chain_anchors WHERE agreement_id = ? AND report_id = ?`,
		hexNo0x32(agID), hexNo0x32(repID)).Scan(&anchorState).Error)
	require.Equal(t, "confirmed", anchorState)
}

func TestHardhat_Listener_EventBusReceivesPostCommitEvents(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "chn04-03-a")
	nodeB := setupRegisteredNode(t, cfg, "chn04-03-b")
	agID := uniqueHash("chn04-03-ag")
	repID := uniqueHash("chn04-03-rep")
	ch := uniqueHash("chn04-03-ch")
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400

	prop := eip712.Proposal{
		AgreementID: agID, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 2, Deadline: far,
	}
	_, err = nodeA.Agr.Propose(ctx, prop, signProposal(t, nodeA.Agr, nodeA.OffKey, prop))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, prop.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)
	_, err = nodeB.Agr.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, nodeB.Agr, nodeB.OffKey, agID, repID, ch))
	require.NoError(t, err)
	_, err = nodeA.Agr.DisputeReport(ctx, agID, repID, uniqueHash("bad-computed"))
	require.NoError(t, err)

	bus := chaintq.NewEventBus(0)
	sub, cancel := bus.Subscribe(ctx, embassyports.EventFilter{})
	defer cancel()

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements), Bus: bus}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t1-chn04-03", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	seenEvents := map[string]embassyports.ChainEvent{}
	for {
		select {
		case ev := <-sub:
			seenEvents[ev.Event] = ev
		default:
			goto done
		}
	}
done:
	require.Contains(t, seenEvents, "OfficerSet")
	require.Contains(t, seenEvents, "ReportDisputed")
	disp := seenEvents["ReportDisputed"]
	require.Equal(t, addrLower(common.HexToAddress(cfg.Agreements)), disp.Contract)
	require.NotEmpty(t, disp.TxHash)
	require.True(t, json.Valid(disp.Payload))
}

func TestHardhat_Listener_OnRolesCallbackFiresPostCommit(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	node := setupRegisteredNode(t, cfg, "chn04-04")
	dFrz, err := node.Reg.FreezeDigest(ctx, node.OpAddr, far)
	require.NoError(t, err)
	_, err = node.Reg.FreezeNode(ctx, node.OpAddr, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, node.Owner, dFrz)})
	require.NoError(t, err)

	var rolesInDBAtCallback atomic.Bool
	var callbackCount atomic.Int32
	p := &chaintq.Projector{
		DB:       db,
		ChainID:  uint64(e2eChainID),
		Registry: common.HexToAddress(cfg.Registry),
		OnRoles: func() {
			callbackCount.Add(1)
			var cnt int64
			db.Raw(`SELECT COUNT(*) FROM embassy_chain_officers WHERE node_addr = ?`, addrLower(node.OpAddr)).Scan(&cnt)
			if cnt > 0 {
				rolesInDBAtCallback.Store(true)
			}
		},
	}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t1-chn04-04", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	require.GreaterOrEqual(t, callbackCount.Load(), int32(3)) // NodeOwnerBound, OfficerSet, NodeFrozen
	require.True(t, rolesInDBAtCallback.Load(), "OnRoles must fire after DB commit so rows are visible")
}

func TestHardhat_Listener_AuditHeadAnchoredMirrorsOwnAuditEntryImmutably(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	node := setupRegisteredNode(t, cfg, "chn04-05")
	headHash := uniqueHash("audit-42")
	require.NoError(t, db.Exec(`INSERT INTO embassy_audit_entries (idx, ts, event_type, actor, payload_refs, payload_hash, prev_hash, entry_hash)
		VALUES (42, 1000, 'TEST', ?, '{}', 'ph', '00', ?)`, addrLower(node.OpAddr), hexNo0x32(headHash)).Error)

	txh, err := node.Agr.AnchorAuditHead(ctx, 42, headHash)
	require.NoError(t, err)

	p := &chaintq.Projector{
		DB:         db,
		ChainID:    uint64(e2eChainID),
		Registry:   common.HexToAddress(cfg.Registry),
		Agreements: common.HexToAddress(cfg.Agreements),
		Self:       node.OpAddr,
	}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t1-chn04-05", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	var gotHead, gotTx string
	require.NoError(t, db.Raw(`SELECT head_hash, tx_hash FROM embassy_audit_anchors WHERE idx = 42`).Row().Scan(&gotHead, &gotTx))
	require.Equal(t, hexNo0x32(headHash), gotHead)
	require.Equal(t, strings.ToLower(txh), gotTx)

	// Append-only trigger on embassy_audit_entries remains intact
	err = db.Exec(`UPDATE embassy_audit_entries SET actor = 'tamper' WHERE idx = 42`).Error
	require.Error(t, err)
}

func TestHardhat_Listener_ListenerCheckpointResumesAcrossRestart(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	node := setupRegisteredNode(t, cfg, "chn04-06")
	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements)}
	l1, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t1-chn04-06", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l1)

	var cp1 models.ChainCheckpoint
	require.NoError(t, db.Where("name = ?", "t1-chn04-06").Take(&cp1).Error)

	// Emit new event at B1 > B0
	_, err = node.Agr.AnchorAuditHead(ctx, 1, uniqueHash("after-restart"))
	require.NoError(t, err)

	var seenBlocks []uint64
	l2, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name:       "t1-chn04-06",
		Addresses:  p.Addresses(),
		Topics:     p.Topics(),
		StartBlock: 0, // must be ignored in favor of saved checkpoint
		Handler: func(ctx context.Context, lg types.Log) error {
			seenBlocks = append(seenBlocks, lg.BlockNumber)
			return p.Handle(ctx, lg)
		},
	})
	require.NoError(t, err)
	drainListener(t, l2)

	require.Len(t, seenBlocks, 1)
	require.GreaterOrEqual(t, seenBlocks[0], cp1.NextBlock)
}

func TestHardhat_Listener_ListenerEnforces100BlockWindowCatchup(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	node := setupRegisteredNode(t, cfg, "chn04-b01")
	mineBlocks(t, cfg.RPCURL, 250)
	_, err = node.Agr.AnchorAuditHead(ctx, 1, uniqueHash("b250"))
	require.NoError(t, err)

	// Spy on FilterLogs via proxy to record [from, to] ranges
	var mu sync.Mutex
	var ranges [][2]uint64
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, _ json.RawMessage, params []json.RawMessage, _ http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_getLogs" && len(params) > 0 {
			var q struct {
				FromBlock string `json:"fromBlock"`
				ToBlock   string `json:"toBlock"`
			}
			if json.Unmarshal(params[0], &q) == nil {
				var f, t uint64
				_, _ = json.Marshal(q)
				_, _ = hexToU64(q.FromBlock, &f)
				_, _ = hexToU64(q.ToBlock, &t)
				mu.Lock()
				ranges = append(ranges, [2]uint64{f, t})
				mu.Unlock()
			}
		}
		return false
	}

	proxySrc, err := chain.NewRPCLogSource(proxy.URL())
	require.NoError(t, err)
	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements)}
	l, err := chaintq.NewListener(db, proxySrc, chaintq.ListenerConfig{
		Name: "t2-chn04-01", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	steps := drainListener(t, l)
	require.GreaterOrEqual(t, steps, 3)

	mu.Lock()
	defer mu.Unlock()
	for _, rg := range ranges {
		require.LessOrEqual(t, rg[1]-rg[0]+1, uint64(chaintq.LogWindow), "window %v exceeds LogWindow=100", rg)
	}
}

func hexToU64(s string, dst *uint64) (bool, error) {
	s = strings.TrimPrefix(s, "0x")
	var v uint64
	for _, c := range s {
		v <<= 4
		switch {
		case c >= '0' && c <= '9':
			v |= uint64(c - '0')
		case c >= 'a' && c <= 'f':
			v |= uint64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v |= uint64(c-'A') + 10
		}
	}
	*dst = v
	return true, nil
}

func TestHardhat_Listener_IgnoresRemovedSpoofedAndOutOfWindowLogs(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	regAddr := common.HexToAddress(cfg.Registry)
	agrAddr := common.HexToAddress(cfg.Agreements)
	bus := chaintq.NewEventBus(16)
	ch, cancel := bus.Subscribe(ctx, embassyports.EventFilter{})
	defer cancel()

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: regAddr, Agreements: agrAddr, Bus: bus}

	// Build a valid-shaped OfficerSet log
	nodeAddr := common.HexToAddress("0x00000000000000000000000000000000000000a9")
	offAddr := common.HexToAddress("0x00000000000000000000000000000000000000b9")
	data := make([]byte, 64)
	data[31] = 1
	data[63] = 1
	baseLog := types.Log{
		Address:     regAddr,
		Topics:      []common.Hash{chain.TopicOfficerSet, common.BytesToHash(nodeAddr.Bytes()), common.BytesToHash(offAddr.Bytes())},
		Data:        data,
		BlockNumber: 5,
		Index:       0,
		TxHash:      uniqueHash("spoof-tx"),
	}

	// (a) Removed: true
	removed := baseLog
	removed.Removed = true
	require.NoError(t, p.Handle(ctx, removed))

	// (b) Spoofed contract address
	spoof := baseLog
	spoof.Address = common.HexToAddress("0x000000000000000000000000000000000000dead")
	require.NoError(t, p.Handle(ctx, spoof))

	// (c) BlockNumber > to via Listener.Step
	outOfWindow := baseLog
	outOfWindow.BlockNumber = 999
	src := &scriptedLogSource{finalized: 10, logs: []types.Log{removed, spoof, outOfWindow}}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t2-chn04-02", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	var evCount, offCount int64
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM embassy_chain_events`).Scan(&evCount).Error)
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM embassy_chain_officers`).Scan(&offCount).Error)
	require.Zero(t, evCount)
	require.Zero(t, offCount)

	select {
	case ev := <-ch:
		t.Fatalf("unexpected bus event: %+v", ev)
	default:
	}
}

type scriptedLogSource struct {
	mu        sync.Mutex
	finalized uint64
	logs      []types.Log
	errNext   error
}

func (s *scriptedLogSource) FinalizedBlock(context.Context) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finalized, nil
}

func (s *scriptedLogSource) FilterLogs(_ context.Context, _, _ uint64, _ []common.Address, _ []common.Hash) ([]types.Log, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.errNext != nil {
		err := s.errNext
		s.errNext = nil
		return nil, err
	}
	return append([]types.Log(nil), s.logs...), nil
}

func TestHardhat_Listener_ReplayDedupPreventsDoubleCount(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "chn04-b03-a")
	nodeB := setupRegisteredNode(t, cfg, "chn04-b03-b")
	agID := uniqueHash("chn04-b03-ag")
	repID := uniqueHash("chn04-b03-rep")
	ch := uniqueHash("chn04-b03-ch")
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400

	prop := eip712.Proposal{
		AgreementID: agID, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 2, Deadline: far,
	}
	_, err = nodeA.Agr.Propose(ctx, prop, signProposal(t, nodeA.Agr, nodeA.OffKey, prop))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, prop.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)
	_, err = nodeB.Agr.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, nodeB.Agr, nodeB.OffKey, agID, repID, ch))
	require.NoError(t, err)
	_, err = nodeA.Agr.ConfirmReceipt(ctx, agID, repID)
	require.NoError(t, err)

	bus := chaintq.NewEventBus(128)
	busCh, cancel := bus.Subscribe(ctx, embassyports.EventFilter{Events: []string{"ReceiptConfirmed"}})
	defer cancel()

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements), Bus: bus}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t2-chn04-03", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	<-busCh // 1st ReceiptConfirmed

	// Reset checkpoint & seen-set to force full replay
	require.NoError(t, db.Exec(`DELETE FROM chain_checkpoints`).Error)
	require.NoError(t, db.Exec(`DELETE FROM chain_event_seens`).Error)
	l2, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t2-chn04-03", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l2)

	var confirmed int
	require.NoError(t, db.Raw(`SELECT confirmed FROM embassy_chain_agreements WHERE agreement_id = ?`, hexNo0x32(agID)).Scan(&confirmed).Error)
	require.Equal(t, 1, confirmed)

	select {
	case ev := <-busCh:
		t.Fatalf("replay emitted duplicate event: %+v", ev)
	default:
	}
}

func TestHardhat_Listener_OrderingGuardBlocksStaleOverwrite(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	regAddr := common.HexToAddress(cfg.Registry)
	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: regAddr}
	nodeAddr := common.HexToAddress("0x00000000000000000000000000000000000000c1")
	offAddr := common.HexToAddress("0x00000000000000000000000000000000000000c2")

	mkOfficerLog := func(blk uint64, idx uint, active bool, txTag string) types.Log {
		data := make([]byte, 64)
		if active {
			data[31] = 1
		}
		data[63] = 1
		return types.Log{
			Address:     regAddr,
			Topics:      []common.Hash{chain.TopicOfficerSet, common.BytesToHash(nodeAddr.Bytes()), common.BytesToHash(offAddr.Bytes())},
			Data:        data,
			BlockNumber: blk,
			Index:       idx,
			TxHash:      uniqueHash(txTag),
		}
	}

	require.NoError(t, p.Handle(ctx, mkOfficerLog(50, 2, false, "newer-50")))
	require.NoError(t, p.Handle(ctx, mkOfficerLog(49, 9, true, "older-49")))

	var active bool
	require.NoError(t, db.Raw(`SELECT active FROM embassy_chain_officers WHERE node_addr = ? AND officer_addr = ?`,
		addrLower(nodeAddr), addrLower(offAddr)).Scan(&active).Error)
	require.False(t, active, "older event must not overwrite newer officer state")
}

func TestHardhat_Listener_HandlerFailureHoldsCheckpointAndRunRetriesWithBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db := newEmbassyDB(t)

	addr := common.HexToAddress("0x00000000000000000000000000000000000000e1")
	lg := types.Log{
		Address:     addr,
		Topics:      []common.Hash{chain.TopicOfficerSet},
		BlockNumber: 12,
		Index:       0,
		TxHash:      uniqueHash("fail-12"),
	}
	src := &scriptedLogSource{finalized: 15, logs: []types.Log{lg}}

	var attempts atomic.Int32
	doneCh := make(chan struct{})
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name:       "t2-chn04-05",
		Addresses:  []common.Address{addr},
		Topics:     []common.Hash{chain.TopicOfficerSet},
		StartBlock: 12,
		PollEvery:  50 * time.Millisecond,
		Handler: func(_ context.Context, _ types.Log) error {
			n := attempts.Add(1)
			if n == 1 {
				return errors.New("transient db error")
			}
			close(doneCh)
			return nil
		},
	})
	require.NoError(t, err)

	// Step fails -> checkpoint does not advance
	_, err = l.Step(ctx)
	require.Error(t, err)
	var cpCount int64
	require.NoError(t, db.Model(&models.ChainCheckpoint{}).Where("name = ?", "t2-chn04-05").Count(&cpCount).Error)
	require.Zero(t, cpCount, "checkpoint must not advance on handler error")

	// Run retries with backoff and recovers block 12 without skipping
	go func() { _ = l.Run(ctx) }()
	select {
	case <-doneCh:
	case <-time.After(5 * time.Second):
		t.Fatal("listener Run did not retry and recover block 12")
	}
	cancel()
	require.Eventually(t, func() bool {
		var cp models.ChainCheckpoint
		return db.Where("name = ?", "t2-chn04-05").Take(&cp).Error == nil && cp.NextBlock == 16
	}, 2*time.Second, 20*time.Millisecond)
}

func TestHardhat_Listener_EventBusSmallBufferNonBlockingDropCount(t *testing.T) {
	bus := chaintq.NewEventBus(2)
	ch, cancel := bus.Subscribe(context.Background(), embassyports.EventFilter{})
	defer cancel()

	for i := 0; i < 5; i++ {
		bus.Publish(embassyports.ChainEvent{Event: "OfficerSet", BlockNumber: uint64(i + 1)})
	}
	require.EqualValues(t, 3, bus.Dropped())
	require.Len(t, ch, 2)
}

func TestHardhat_Listener_AmbiguousSendPlus120BlockCatchUpAndDedup(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "pair09-a")
	nodeB := setupRegisteredNode(t, cfg, "pair09-b")
	agID := uniqueHash("pair09-ag")
	repID := uniqueHash("pair09-rep")
	ch := uniqueHash("pair09-ch")
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400

	prop := eip712.Proposal{
		AgreementID: agID, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 1, Deadline: far,
	}
	_, err = nodeA.Agr.Propose(ctx, prop, signProposal(t, nodeA.Agr, nodeA.OffKey, prop))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, prop.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)

	// Inject ErrSendAmbiguous while forwarding anchorReport to Hardhat
	var drop atomic.Bool
	drop.Store(true)
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, _ json.RawMessage, params []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_sendRawTransaction" && drop.Swap(false) {
			body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
			if resp, err := http.Post(cfg.RPCURL, "application/json", strings.NewReader(string(body))); err == nil {
				_ = resp.Body.Close()
			}
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
				}
			}
			return true
		}
		return false
	}

	agrBProxy, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, nodeB.OpHex, e2eChainID)
	require.NoError(t, err)
	_, err = agrBProxy.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, agrBProxy, nodeB.OffKey, agID, repID, ch))
	var amb *chain.ErrSendAmbiguous
	require.ErrorAs(t, err, &amb)

	mineBlocks(t, cfg.RPCURL, 120)

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements)}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t3-pair-09", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	steps := drainListener(t, l)
	require.GreaterOrEqual(t, steps, 2)

	var cnt int64
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM embassy_chain_anchors WHERE agreement_id = ? AND report_id = ?`,
		hexNo0x32(agID), hexNo0x32(repID)).Scan(&cnt).Error)
	require.EqualValues(t, 1, cnt)
}

func TestHardhat_Listener_AuditHeadAnchorsOnlySelfNodePreservingImmutability(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "pair12-a")
	nodeB := setupRegisteredNode(t, cfg, "pair12-b")

	hA10 := uniqueHash("a-10")
	hB10 := uniqueHash("b-10")
	require.NoError(t, db.Exec(`INSERT INTO embassy_audit_entries (idx, ts, event_type, actor, payload_refs, payload_hash, prev_hash, entry_hash)
		VALUES (10, 1000, 'TEST', ?, '{}', 'p10', '00', ?), (20, 2000, 'TEST', ?, '{}', 'p20', '01', 'eh20')`,
		addrLower(nodeA.OpAddr), hexNo0x32(hA10), addrLower(nodeA.OpAddr)).Error)

	txA, err := nodeA.Agr.AnchorAuditHead(ctx, 10, hA10)
	require.NoError(t, err)
	_, err = nodeB.Agr.AnchorAuditHead(ctx, 10, hB10)
	require.NoError(t, err)

	p := &chaintq.Projector{
		DB:         db,
		ChainID:    uint64(e2eChainID),
		Registry:   common.HexToAddress(cfg.Registry),
		Agreements: common.HexToAddress(cfg.Agreements),
		Self:       nodeA.OpAddr,
	}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t3-pair-12", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	var rows []struct {
		Idx      int64
		HeadHash string
		TxHash   string
	}
	require.NoError(t, db.Raw(`SELECT idx, head_hash, tx_hash FROM embassy_audit_anchors`).Scan(&rows).Error)
	require.Len(t, rows, 1)
	require.EqualValues(t, 10, rows[0].Idx)
	require.Equal(t, hexNo0x32(hA10), rows[0].HeadHash)
	require.Equal(t, strings.ToLower(txA), rows[0].TxHash)
}
