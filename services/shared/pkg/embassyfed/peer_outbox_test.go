package embassyfed

import (
	"context"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

func TestPeerDeliveriesNameTheirSubject(t *testing.T) {
	db := testDB(t)
	id := "0x" + strings.Repeat("ab", 32)
	cases := []struct {
		kind string
		body any
		want string
	}{
		{kindAgreementTerms, termsBody{Terms: canon.Terms{AgreementID: id}}, id},
		{kindChangeRequest, changeBody{AgreementID: id, Reason: "private"}, id},
		{kindTermsMismatch, mismatchBody{AgreementID: id, Reason: "private"}, id},
		{kindChangeRequest, changeBody{AgreementID: "not an id"}, ""},
		{kindPairRequest, pairRequestBody{Endpoint: "https://private"}, ""},
		{kindPairAccept, struct{}{}, ""},
		{"other", "text", ""},
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		for _, c := range cases {
			if _, err := Enqueue(tx, "0x01", "https://private", c.kind, c.body); err != nil {
				return err
			}
		}
		return tx.Create(&models.OutboxEvent{Topic: TopicPeerSend, Payload: "broken"}).Error
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := New(Config{DB: db}).PeerDeliveries(context.Background())
	if err != nil || len(rows) != len(cases)+1 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	if rows[0].Kind != "" || rows[0].AgreementID != "" {
		t.Fatalf("broken payload: %+v", rows[0])
	}
	for i, c := range cases {
		row := rows[len(rows)-1-i] // newest first
		if row.Kind != c.kind || row.AgreementID != c.want {
			t.Errorf("%s: got %q %q, want agreement %q", c.kind, row.Kind, row.AgreementID, c.want)
		}
	}
}
