package chaintq

import (
	"context"
	"os"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// Listener + Projector against a real Hardhat node (F-CHN-04). Run after
// chain's TestHardhat_RegistryV2AndAgreements filled the chain (same env):
//
//	EMBASSY_HARDHAT_RPC=http://127.0.0.1:8545 EMBASSY_REGISTRY_ADDRESS=… \
//	EMBASSY_AGREEMENTS_ADDRESS=… go test ./pkg/chaintq -run Hardhat -v
//
// It reads with the `finalized` tag in ≤100-block windows, exactly like the
// chain worker, then rewinds the cursor and replays everything: the read model
// and the event log must not change.
func TestHardhat_ListenerProjectsFinalizedEvents(t *testing.T) {
	rpcURL := os.Getenv("EMBASSY_HARDHAT_RPC")
	reg, agr := os.Getenv("EMBASSY_REGISTRY_ADDRESS"), os.Getenv("EMBASSY_AGREEMENTS_ADDRESS")
	if rpcURL == "" || reg == "" || agr == "" {
		t.Skip("EMBASSY_HARDHAT_RPC / EMBASSY_REGISTRY_ADDRESS / EMBASSY_AGREEMENTS_ADDRESS not set")
	}
	ctx := context.Background()
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, db.AutoMigrate(&models.ChainCheckpoint{}, &models.ChainEventSeen{}))
			src, err := chain.NewRPCLogSource(rpcURL)
			require.NoError(t, err)
			bus := NewEventBus(1024)
			ch, cancel := bus.Subscribe(ctx, embassyports.EventFilter{Events: []string{"OfficerSet"}})
			defer cancel()
			p := &Projector{DB: db, ChainID: 31337, Registry: common.HexToAddress(reg), Agreements: common.HexToAddress(agr), Bus: bus}
			l, err := NewListener(db, src, ListenerConfig{Name: "hardhat", Addresses: p.Addresses(), Topics: p.Topics(), Handler: p.Handle})
			require.NoError(t, err)

			drain := func() {
				for i := 0; i < 10_000; i++ {
					moved, err := l.Step(ctx)
					require.NoError(t, err)
					if !moved {
						return
					}
				}
				t.Fatal("listener never caught up")
			}
			drain()

			counts := func() map[string]int64 {
				out := map[string]int64{}
				for _, tbl := range []string{"embassy_chain_events", "embassy_chain_node_owners", "embassy_chain_officers",
					"embassy_chain_agreements", "embassy_chain_anchors"} {
					var n int64
					db.Raw(`SELECT COUNT(*) FROM ` + tbl).Scan(&n)
					out[tbl] = n
				}
				return out
			}
			first := counts()
			for tbl, n := range first {
				require.Positive(t, n, "%s is empty — run chain's Hardhat test first", tbl)
			}
			var fulfilled int64
			db.Raw(`SELECT COUNT(*) FROM embassy_chain_agreements WHERE status = 'fulfilled' AND confirmed = max_runs`).Scan(&fulfilled)
			require.Positive(t, fulfilled)
			var frozen int64
			db.Raw(`SELECT COUNT(*) FROM embassy_chain_node_owners WHERE frozen`).Scan(&frozen)
			require.Positive(t, frozen)
			select {
			case ev := <-ch:
				require.Equal(t, "OfficerSet", ev.Event)
			default:
				t.Fatal("no OfficerSet reached the bus")
			}

			// Replay from block 0 (lost checkpoint): nothing changes.
			require.NoError(t, db.Exec(`DELETE FROM chain_checkpoints`).Error)
			require.NoError(t, db.Exec(`DELETE FROM chain_event_seens`).Error)
			drain()
			require.Equal(t, first, counts())
		})
	}
}
