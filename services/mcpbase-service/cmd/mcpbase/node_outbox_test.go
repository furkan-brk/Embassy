package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestDashboardPeerOutbox(t *testing.T) {
	for _, provider := range []bool{false, true} {
		name := "requester"
		if provider {
			name = "provider"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			wallet := strings.ToLower(crypto.PubkeyToAddress(key.PublicKey).Hex())
			t.Setenv("EMBASSY_NODE_ADDR", testNodeAddr)
			t.Setenv("EMBASSY_JWT_SECRET", strings.Repeat("k", minJWTSecretBytes))
			t.Setenv("EMBASSY_OPERATOR_WALLETS", wallet)
			node, err := newNodeAPI()
			if err != nil {
				t.Fatal(err)
			}
			db := sqliteDB(t)
			if err := db.AutoMigrate(&models.OutboxEvent{}, &embassyfed.InboundReport{}); err != nil {
				t.Fatal(err)
			}
			wakes := 0
			node.fed = embassyfed.New(embassyfed.Config{DB: db, Notify: func() { wakes++ }})
			if provider {
				store, err := embassy.NewFileStore(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				node.store = store
			}
			router, err := node.dashboardRouter(ctx, nil, nil, embassy.Config{})
			if err != nil {
				t.Fatal(err)
			}
			h := gateway.NewEdgeReverseProxy(router, node.edgeConfig(gateway.SurfaceDashboard))
			token := loginOfficer(t, h, key, wallet)
			for _, path := range []string{"/api/v1/outbox", "/api/v1/inbound"} {
				rec := get(t, h, path, token)
				if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total":0`) {
					t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
				}
			}
			agreement := "0x" + strings.Repeat("ab", 32)
			payload := `{"peer":"p","endpoint":"https://private-endpoint","envelope":{"message_id":"m","kind":"agreement.change_request",` +
				`"body":{"agreement_id":"` + agreement + `","reason":"private-reason"}}}`
			for id, topic := range map[uint]string{42: embassyfed.TopicPeerSend, 43: models.TopicAgentCreated} {
				row := models.OutboxEvent{ID: id, Topic: topic, AggregateID: testNodeAddr,
					Payload: payload, LastError: "private-endpoint", State: models.OutboxStateDead, Attempts: 12}
				if err := db.Create(&row).Error; err != nil {
					t.Fatal(err)
				}
			}
			want := 1
			if provider {
				err := node.store.SaveReport(embassy.Report{UID: "report-42", State: embassy.StateReportDead, Status: embassy.StatusSuccess})
				if err != nil {
					t.Fatal(err)
				}
				want++
			}
			rec := get(t, h, "/api/v1/outbox", token)
			var list struct{ Envelopes []map[string]any }
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &list) != nil ||
				len(list.Envelopes) != want || strings.Contains(rec.Body.String(), "private-") {
				t.Fatalf("outbox: %d %s", rec.Code, rec.Body)
			}
			peer := list.Envelopes[want-1]
			if peer["envelopeId"] != "peer:42" || peer["status"] != "dead" || peer["peerWallet"] != testNodeAddr {
				t.Fatalf("peer metadata: %v", peer)
			}
			if peer["kind"] != "agreement.change_request" || peer["agreementId"] != agreement {
				t.Fatalf("peer subject: %v", peer)
			}
			retry := func(id string, want int) {
				t.Helper()
				res := postJSON(t, h, "/api/v1/outbox/peer%3A"+id+"/retry", nil, token)
				if res.Code != want {
					t.Fatalf("retry %s: %d %s, want %d", id, res.Code, res.Body, want)
				}
			}
			retry("43", http.StatusNotFound)
			retry("42", http.StatusOK)
			retry("42", http.StatusBadRequest)
			var row models.OutboxEvent
			if err := db.First(&row, 42).Error; err != nil || row.State != models.OutboxStatePending ||
				row.Attempts != 0 || row.LastError != "" || row.Payload != payload || wakes != 1 {
				t.Fatalf("requeue state=%s attempts=%d wakes=%d err=%v", row.State, row.Attempts, wakes, err)
			}
			if err := db.First(&models.OutboxEvent{}, "id = ? AND state = ?", 43, models.OutboxStateDead).Error; err != nil {
				t.Fatalf("unrelated event changed: %v", err)
			}
		})
	}
}
