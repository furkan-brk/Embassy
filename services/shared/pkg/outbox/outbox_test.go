package outbox

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

type agentPayload struct {
	AgentID uint   `json:"agent_id"`
	Name    string `json:"name"`
}

func countEvents(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&models.OutboxEvent{}).Count(&n).Error; err != nil {
		t.Fatalf("count events: %v", err)
	}
	return n
}

func countUsers(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&models.User{}).Count(&n).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	return n
}

func TestEmit_CommitsWithTheRecord(t *testing.T) {
	db := testutil.NewTestDB(t)

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.User{WalletAddress: "0xabc"}).Error; err != nil {
			return err
		}
		return Emit(tx, "agent.created", "42", agentPayload{AgentID: 42, Name: "Scout"})
	})
	if err != nil {
		t.Fatalf("transaction: %v", err)
	}

	if got := countUsers(t, db); got != 1 {
		t.Fatalf("users = %d, want 1", got)
	}
	var ev models.OutboxEvent
	if err := db.First(&ev).Error; err != nil {
		t.Fatalf("load event: %v", err)
	}
	if ev.Topic != "agent.created" || ev.AggregateID != "42" {
		t.Fatalf("event = %+v, want topic agent.created aggregate 42", ev)
	}
	if ev.State != models.OutboxStatePending || ev.Attempts != 0 {
		t.Fatalf("new event state=%q attempts=%d, want pending/0", ev.State, ev.Attempts)
	}
	var p agentPayload
	if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil || p.AgentID != 42 || p.Name != "Scout" {
		t.Fatalf("payload %q decoded to %+v (err %v)", ev.Payload, p, err)
	}
}

func TestEmit_RollsBackWithTheRecord(t *testing.T) {
	db := testutil.NewTestDB(t)
	boom := errors.New("credit deduction failed")

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.User{WalletAddress: "0xabc"}).Error; err != nil {
			return err
		}
		if err := Emit(tx, "agent.created", "42", agentPayload{AgentID: 42}); err != nil {
			return err
		}
		return boom // a later step of the same unit of work fails
	})
	if !errors.Is(err, boom) {
		t.Fatalf("transaction err = %v, want %v", err, boom)
	}

	if got := countUsers(t, db); got != 0 {
		t.Fatalf("users = %d after rollback, want 0", got)
	}
	if got := countEvents(t, db); got != 0 {
		t.Fatalf("events = %d after rollback, want 0", got)
	}
}

func TestEmit_FailureRollsBackTheRecord(t *testing.T) {
	db := testutil.NewTestDB(t)

	// An unencodable payload fails Emit, and returning that error must take
	// the business row down with it.
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.User{WalletAddress: "0xabc"}).Error; err != nil {
			return err
		}
		return Emit(tx, "agent.created", "42", map[string]any{"bad": make(chan int)})
	})
	if err == nil {
		t.Fatal("transaction succeeded with an unencodable payload")
	}
	if got := countUsers(t, db); got != 0 {
		t.Fatalf("users = %d, want 0", got)
	}
	if got := countEvents(t, db); got != 0 {
		t.Fatalf("events = %d, want 0", got)
	}
}

func TestEmit_Validation(t *testing.T) {
	db := testutil.NewTestDB(t)

	cases := []struct {
		name        string
		tx          *gorm.DB
		topic, agg  string
		wantErrPart string
	}{
		{"nil tx", nil, "agent.created", "1", "transaction"},
		{"empty topic", db, "", "1", "topic"},
		{"long topic", db, strings.Repeat("t", maxTopicLen+1), "1", "topic"},
		{"empty aggregate", db, "agent.created", "", "aggregate"},
		{"long aggregate", db, "agent.created", strings.Repeat("a", maxAggregateIDLen+1), "aggregate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Emit(tc.tx, tc.topic, tc.agg, nil)
			if err == nil || !strings.Contains(err.Error(), tc.wantErrPart) {
				t.Fatalf("Emit err = %v, want one mentioning %q", err, tc.wantErrPart)
			}
		})
	}
	if got := countEvents(t, db); got != 0 {
		t.Fatalf("events = %d after rejected emits, want 0", got)
	}
}

func TestEvent_Decode(t *testing.T) {
	ev := Event{ID: 7, Topic: "agent.created", Payload: json.RawMessage(`{"agent_id":9,"name":"x"}`)}
	var p agentPayload
	if err := ev.Decode(&p); err != nil || p.AgentID != 9 {
		t.Fatalf("Decode = %+v, %v", p, err)
	}
	bad := Event{ID: 8, Topic: "agent.created", Payload: json.RawMessage(`not json`)}
	if err := bad.Decode(&p); err == nil {
		t.Fatal("Decode accepted invalid JSON")
	}
}

func TestPermanent(t *testing.T) {
	if Permanent(nil) != nil {
		t.Fatal("Permanent(nil) should stay nil")
	}
	base := errors.New("bad payload")
	wrapped := Permanent(base)
	if !isPermanent(wrapped) || !errors.Is(wrapped, base) {
		t.Fatalf("Permanent lost its marker or its cause: %v", wrapped)
	}
	if isPermanent(base) {
		t.Fatal("plain error reported as permanent")
	}
}
