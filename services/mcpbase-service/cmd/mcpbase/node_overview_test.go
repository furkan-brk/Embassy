package main

import (
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/models"
)

func TestOverviewDelivered(t *testing.T) {
	cases := []struct {
		name        string
		withFed     bool
		withStore   bool
		wantPresent bool
		wantDeliv   int
		wantRetries int
	}{
		{name: "none", wantPresent: false},
		{name: "requester_peer_outbox_only", withFed: true, wantPresent: true, wantDeliv: 2, wantRetries: 3},
		{name: "provider_reports_and_peer_outbox", withFed: true, withStore: true, wantPresent: true, wantDeliv: 3, wantRetries: 4},
		{name: "store_only", withStore: true, wantPresent: true, wantDeliv: 1, wantRetries: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &nodeAPI{}
			if tc.withFed {
				db := sqliteDB(t)
				if err := db.AutoMigrate(&models.OutboxEvent{}); err != nil {
					t.Fatal(err)
				}
				rows := []models.OutboxEvent{
					{ID: 1, Topic: embassyfed.TopicPeerSend, AggregateID: testNodeAddr, State: models.OutboxStateDelivered, Attempts: 1},
					{ID: 2, Topic: embassyfed.TopicPeerSend, AggregateID: testNodeAddr, State: models.OutboxStateDelivered, Attempts: 3},
					{ID: 3, Topic: embassyfed.TopicPeerSend, AggregateID: testNodeAddr, State: models.OutboxStateDead, Attempts: 2},
					{ID: 4, Topic: models.TopicAgentCreated, AggregateID: testNodeAddr, State: models.OutboxStateDelivered, Attempts: 5},
				}
				for _, row := range rows {
					if err := db.Create(&row).Error; err != nil {
						t.Fatal(err)
					}
				}
				node.fed = embassyfed.New(embassyfed.Config{DB: db})
			}
			if tc.withStore {
				store, err := embassy.NewFileStore(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				if err := store.SaveReport(embassy.Report{UID: "rep-1", State: embassy.StateReportDelivered, Status: embassy.StatusSuccess, Attempts: 2}); err != nil {
					t.Fatal(err)
				}
				if err := store.SaveReport(embassy.Report{UID: "rep-2", State: embassy.StateReportDead, Status: embassy.StatusSuccess, Attempts: 1}); err != nil {
					t.Fatal(err)
				}
				node.store = store
			}

			out, err := (&dashboardNodePort{node: node}).Overview(t.Context())
			if err != nil {
				t.Fatalf("Overview error: %v", err)
			}
			got, ok := out["delivered"]
			if ok != tc.wantPresent {
				t.Fatalf("delivered present = %v, want %v (out=%v)", ok, tc.wantPresent, out)
			}
			if !tc.wantPresent {
				return
			}
			if got != tc.wantDeliv || out["retries"] != tc.wantRetries {
				t.Fatalf("got delivered=%v retries=%v, want %d %d", got, out["retries"], tc.wantDeliv, tc.wantRetries)
			}
		})
	}
}
