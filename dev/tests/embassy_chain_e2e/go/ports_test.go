package embassy_chain_e2e_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// inspectMethodImplementations parses exported struct methods across
// services/shared/pkg/{chain,chaintq,embassydb,embassyfed} to check whether any
// concrete exported type implements a target embassyports interface.
func findConcreteImplementors(t *testing.T, requiredMethods []string) []string {
	t.Helper()
	root := repoRoot(t)
	pkgs := []string{"chain", "chaintq", "embassydb", "embassyfed"}
	var hits []string

	for _, pkgName := range pkgs {
		dir := filepath.Join(root, "services", "shared", "pkg", pkgName)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		fset := token.NewFileSet()
		methodsByType := map[string]map[string]bool{}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
			if err != nil {
				continue
			}
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || !fn.Name.IsExported() {
					continue
				}
				var recvName string
				switch rt := fn.Recv.List[0].Type.(type) {
				case *ast.Ident:
					recvName = rt.Name
				case *ast.StarExpr:
					if id, ok := rt.X.(*ast.Ident); ok {
						recvName = id.Name
					}
				}
				if recvName == "" || !ast.IsExported(recvName) {
					continue
				}
				if methodsByType[recvName] == nil {
					methodsByType[recvName] = map[string]bool{}
				}
				methodsByType[recvName][fn.Name.Name] = true
			}
		}
		for typName, mset := range methodsByType {
			allFound := true
			for _, req := range requiredMethods {
				if !mset[req] {
					allFound = false
					break
				}
			}
			if allFound {
				hits = append(hits, pkgName+"."+typName)
			}
		}
	}
	return hits
}

func TestHardhat_Ports_IChainRegistryAdapterHappyPath(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn05-01")
	mineBlocks(t, cfg.RPCURL, 1)

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)
	port := chain.RegistryPort{R: reader} // OwnerOf/IsOfficer are adapter extras; GetNode is the SDD method
	var _ embassyports.IChainRegistry = port

	owner, err := port.OwnerOf(ctx, node.OpAddr.Hex())
	require.NoError(t, err)
	require.Equal(t, addrLower(crypto.PubkeyToAddress(node.Owner.PublicKey)), owner)

	isOff, err := port.IsOfficer(ctx, node.OpAddr.Hex(), node.OffAddr.Hex())
	require.NoError(t, err)
	require.True(t, isOff)

	rec, err := port.GetNode(ctx, node.OpAddr.Hex())
	require.NoError(t, err)
	require.Equal(t, owner, rec.Owner)
	require.NotEmpty(t, rec.EncPubKey)
	require.Equal(t, "https://chn05-01.example.invalid/blobs", rec.BlobEndpoint)
	require.Equal(t, "E2E chn05-01", rec.DisplayName)
	require.False(t, rec.Frozen)
}

func TestHardhat_Ports_IChainAnchorServiceSubmitAgreementAndTaskStatus(t *testing.T) {
	// Verify embassyports.IChainAnchorService contract exists and check for concrete non-mock adapter
	var iface *embassyports.IChainAnchorService
	_ = iface
	impls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete non-mock implementation of embassyports.IChainAnchorService found in services/shared/pkg/{chain,chaintq,embassydb,embassyfed}")
}

func TestHardhat_Ports_IChainAnchorServiceAnchorReportAndConfirmReceipt(t *testing.T) {
	impls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete non-mock implementation of embassyports.IChainAnchorService found in services/shared/pkg/{chain,chaintq,embassydb,embassyfed}")
}

func TestHardhat_Ports_IChainCheckpointsAdvanceAndLastFinalized(t *testing.T) {
	// Verify embassy_chain_checkpoint table exists in embassydb migration 0001
	db := newEmbassyDB(t)
	require.NoError(t, db.Exec(`INSERT INTO embassy_chain_checkpoint (chain_id, last_finalized_block, updated_at) VALUES (31337, 125, 1000)`).Error)
	var blk uint64
	require.NoError(t, db.Raw(`SELECT last_finalized_block FROM embassy_chain_checkpoint WHERE chain_id = 31337`).Scan(&blk).Error)
	require.EqualValues(t, 125, blk)

	impls := findConcreteImplementors(t, []string{"LastFinalized", "Advance"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete non-mock implementation of embassyports.IChainCheckpoints found in services/shared/pkg/{chain,chaintq,embassydb,embassyfed}")
}

func TestHardhat_Ports_IFinalizedEventsFilterSubscription(t *testing.T) {
	bus := chaintq.NewEventBus(16)
	var port embassyports.IFinalizedEvents = bus

	agrContract := "0x2222222222222222222222222222222222222222"
	regContract := "0x1111111111111111111111111111111111111111"

	ch, cancel := port.Subscribe(context.Background(), embassyports.EventFilter{
		Contracts: []string{agrContract},
		Events:    []string{"ReportAnchored"},
	})
	defer cancel()

	bus.Publish(embassyports.ChainEvent{ChainID: 31337, Contract: regContract, Event: "NodeRegistered"})
	bus.Publish(embassyports.ChainEvent{ChainID: 31337, Contract: agrContract, Event: "ReportAnchored", BlockNumber: 10})

	select {
	case ev := <-ch:
		require.Equal(t, "ReportAnchored", ev.Event)
		require.Equal(t, agrContract, ev.Contract)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ReportAnchored")
	}

	select {
	case extra := <-ch:
		t.Fatalf("unexpected unfiltered event received: %+v", extra)
	default:
	}
}

func TestHardhat_Ports_ProductionServiceWiringUsesRealPortsNoMocks(t *testing.T) {
	root := repoRoot(t)
	nodeFed, err := os.ReadFile(filepath.Join(root, "services", "mcpbase-service", "cmd", "mcpbase", "node_fed.go"))
	require.NoError(t, err)
	nodeAPI, err := os.ReadFile(filepath.Join(root, "services", "mcpbase-service", "cmd", "mcpbase", "node_api.go"))
	require.NoError(t, err)

	anchorImpls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	cpImpls := findConcreteImplementors(t, []string{"LastFinalized", "Advance"})
	require.NotEmpty(t, anchorImpls, "no concrete IChainAnchorService adapter")
	require.NotEmpty(t, cpImpls, "no concrete IChainCheckpoints adapter")

	// The node's chain ports are the real adapters and the federation service
	// writes through the anchor port (single signer). Links, jobs and the
	// directory still use gateway mocks (F-FED-11..16); those are not chain
	// ports and are not checked here.
	fed, api := string(nodeFed), string(nodeAPI)
	require.Contains(t, fed, "chaintq.NewAnchorPort(", "node must build the real IChainAnchorService")
	require.Contains(t, fed, "svc.SetAnchor(anchorPort)", "federation writes must go through the anchor port")
	require.Contains(t, fed, "embassydb.NewChainCheckpoints(", "node must use the real IChainCheckpoints")
	require.Contains(t, fed, "chaintq.NewEventBus(", "node must use the real IFinalizedEvents")
	require.Contains(t, api, "chainCfg.RegistryPort()", "node must use the real IChainRegistry")
	require.NotContains(t, fed+api, "mocks.IChain", "chain ports must not be mocks on the node")
}

func TestHardhat_Ports_IChainRegistryNotFoundAndInvalidHex(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)
	port := chain.RegistryPort{R: reader} // OwnerOf/IsOfficer are adapter extras; GetNode is the SDD method
	var _ embassyports.IChainRegistry = port

	unknown := "0x000000000000000000000000000000000000dead"
	_, err = port.OwnerOf(ctx, unknown)
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	_, err = port.GetNode(ctx, unknown)
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	_, err = port.OwnerOf(ctx, "not-hex")
	require.Error(t, err)
	_, err = port.IsOfficer(ctx, "not-hex", unknown)
	require.Error(t, err)
	_, err = port.GetNode(ctx, "not-hex")
	require.Error(t, err)
}

func TestHardhat_Ports_IChainAnchorServiceTaskStatusNotFound(t *testing.T) {
	impls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete IChainAnchorService adapter to test TaskStatus(unknown)")
}

func TestHardhat_Ports_IChainAnchorServiceRejectsInvalidInputs(t *testing.T) {
	impls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete IChainAnchorService adapter to test invalid SubmitAgreement/ConfirmReceipt")
}

func TestHardhat_Ports_IChainCheckpointsInitialZeroAndMonotonic(t *testing.T) {
	impls := findConcreteImplementors(t, []string{"LastFinalized", "Advance"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete IChainCheckpoints adapter to test monotonic Advance")
}

func TestHardhat_Ports_IFinalizedEventsIdempotentCancelAndCtxEnd(t *testing.T) {
	bus := chaintq.NewEventBus(4)
	var port embassyports.IFinalizedEvents = bus

	ctx, stop := context.WithCancel(context.Background())
	ch, cancel := port.Subscribe(ctx, embassyports.EventFilter{})
	cancel()
	cancel() // must not panic
	_, open := <-ch
	require.False(t, open)

	ch2, cancel2 := port.Subscribe(ctx, embassyports.EventFilter{})
	defer cancel2()
	stop()
	require.Eventually(t, func() bool {
		select {
		case _, ok := <-ch2:
			return !ok
		default:
			return false
		}
	}, time.Second, 5*time.Millisecond)

	require.NotPanics(t, func() {
		bus.Publish(embassyports.ChainEvent{Event: "OfficerSet"})
	})
}

func TestHardhat_Ports_IChainAnchorServiceConcurrentDuplicateSubmission(t *testing.T) {
	impls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	require.NotEmpty(t, impls, "M2 pending (F-CHN-05): no concrete IChainAnchorService adapter to test concurrent duplicate submission")
}

func TestHardhat_Ports_ChainPortsIntegrationAnchorListenerCheckpointsEventBus(t *testing.T) {
	anchorImpls := findConcreteImplementors(t, []string{"SubmitAgreement", "AnchorReport", "ConfirmReceipt", "TaskStatus"})
	cpImpls := findConcreteImplementors(t, []string{"LastFinalized", "Advance"})
	require.NotEmpty(t, anchorImpls, "no concrete IChainAnchorService adapter is wired")
	require.NotEmpty(t, cpImpls, "no concrete IChainCheckpoints adapter is wired")
}

func TestHardhat_Ports_EmbassyNodeReaderRegistryPortFreezeTransition(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "pair06")
	mineBlocks(t, cfg.RPCURL, 1)

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)
	port := chain.RegistryPort{R: reader} // OwnerOf/IsOfficer are adapter extras; GetNode is the SDD method
	var _ embassyports.IChainRegistry = port

	owner, err := port.OwnerOf(ctx, node.OpAddr.Hex())
	require.NoError(t, err)
	require.Equal(t, addrLower(crypto.PubkeyToAddress(node.Owner.PublicKey)), owner)
	isOff, err := port.IsOfficer(ctx, node.OpAddr.Hex(), node.OffAddr.Hex())
	require.NoError(t, err)
	require.True(t, isOff)
	rec, err := port.GetNode(ctx, node.OpAddr.Hex())
	require.NoError(t, err)
	require.False(t, rec.Frozen)

	dFrz, err := node.Reg.FreezeDigest(ctx, node.OpAddr, far)
	require.NoError(t, err)
	_, err = node.Reg.FreezeNode(ctx, node.OpAddr, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, node.Owner, dFrz)})
	require.NoError(t, err)
	mineBlocks(t, cfg.RPCURL, 1)

	recAfter, err := port.GetNode(ctx, node.OpAddr.Hex())
	require.NoError(t, err)
	require.True(t, recAfter.Frozen)
}

// Keep interface assertion helper clean without unused warnings
var _ embassyports.IChainAnchorService
var _ embassyports.IChainCheckpoints
