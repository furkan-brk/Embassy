package chaintq

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/stretchr/testify/require"
)

func TestEventBus_PortsContract(t *testing.T) {
	bus := NewEventBus(1)
	var iface embassyports.IFinalizedEvents = bus

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	chFiltered, stopFiltered := iface.Subscribe(ctx, embassyports.EventFilter{
		Contracts: []string{"0xAAAA"},
		Events:    []string{"OfficerSet", "ReportAnchored"},
	})
	chAll, stopAll := iface.Subscribe(context.Background(), embassyports.EventFilter{})

	// Publish non-matching contract / event -> filtered subscriber ignores.
	bus.Publish(embassyports.ChainEvent{
		ChainID: 10143, TxHash: "0x1", LogIndex: 0, BlockNumber: 1,
		Contract: "0xbbbb", Event: "OfficerSet", Payload: json.RawMessage(`{}`),
	})
	bus.Publish(embassyports.ChainEvent{
		ChainID: 10143, TxHash: "0x2", LogIndex: 0, BlockNumber: 1,
		Contract: "0xaaaa", Event: "AgreementAccepted", Payload: json.RawMessage(`{}`),
	})

	// At this point chAll (buf 1) has 1 item and dropped 1 item.
	require.Equal(t, int64(1), bus.Dropped())

	// Matching event for filtered subscriber.
	bus.Publish(embassyports.ChainEvent{
		ChainID: 10143, TxHash: "0x3", LogIndex: 1, BlockNumber: 2,
		Contract: "0xaaaa", Event: "OfficerSet", Payload: json.RawMessage(`{"ok":true}`),
	})

	select {
	case ev := <-chFiltered:
		require.Equal(t, "OfficerSet", ev.Event)
		require.Equal(t, "0x3", ev.TxHash)
	case <-time.After(time.Second):
		t.Fatal("expected filtered event")
	}

	// Drain chAll and double-cancel idempotency.
	<-chAll
	stopAll()
	stopAll()
	_, open := <-chAll
	require.False(t, open)

	// Context cancellation closes chFiltered.
	cancel()
	require.Eventually(t, func() bool {
		select {
		case _, ok := <-chFiltered:
			return !ok
		default:
			return false
		}
	}, time.Second, 5*time.Millisecond)
	stopFiltered()
}
