package embassydb

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// F-FND-02: AuditPort is IAuditLog with the SDD Table 33 method names.
func TestAuditPort_SDDMethods(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		v := newVault(t)
		p := AuditPort{Log: NewAuditLog(db), Signer: v}
		sub, cancel := p.Subscribe(ctx, []string{"RUN"})
		defer cancel()
		for i, typ := range []string{"LOGIN", "RUN", "RUN", "LOGIN", "RUN"} {
			if _, err := p.AppendAuditEntry(ctx, typ, "0xabc", map[string]string{"n": string(rune('a' + i))}); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < 3; i++ {
			if e := <-sub; e.EventType != "RUN" {
				t.Fatalf("filtered subscription got %s", e.EventType)
			}
		}
		if _, err := p.AppendAuditEntry(ctx, "", "0xabc", nil); !errors.Is(err, ErrAuditBadRecord) {
			t.Fatalf("empty event type: %v", err)
		}

		page, err := p.QueryEntries(ctx, embassyports.AuditFilter{Limit: 2})
		if err != nil || len(page.Items) != 2 || page.Next != "2" {
			t.Fatalf("page 1: %+v %v", page, err)
		}
		last, _ := p.QueryEntries(ctx, embassyports.AuditFilter{AfterIdx: 4, Limit: 2})
		if len(last.Items) != 1 || last.Next != "" {
			t.Fatalf("last page: %+v", last)
		}

		rep, err := p.VerifyAuditIntegrity(ctx, embassyports.AuditRange{})
		if err != nil || !rep.Valid || rep.CheckedCount != 5 {
			t.Fatalf("verify: %+v %v", rep, err)
		}

		ex, err := p.ExportSigned(ctx, embassyports.AuditRange{FromIdx: 2, ToIdx: 4})
		if err != nil || ex.Count != 3 || ex.FirstIdx != 2 || ex.LastIdx != 4 || ex.Format != "json" {
			t.Fatalf("export: %+v %v", ex, err)
		}
		pub, _ := v.PublicKey(embassyports.PurposePeerSigning)
		bundle := SignedExport{Manifest: ExportManifest{Format: ex.Format, Count: ex.Count, FirstIdx: ex.FirstIdx,
			LastIdx: ex.LastIdx, HeadHash: ex.HeadHash, ContentSHA256: ex.ContentSHA256, ExportedAt: ex.ExportedAt,
			FormatVersion: ex.FormatVersion}, Content: ex.Content, PublicKey: ex.PublicKey, Signature: ex.Signature}
		if err := VerifySignedExport(bundle, pub); err != nil {
			t.Fatalf("port export does not verify: %v", err)
		}
		if _, err := p.ExportSigned(ctx, embassyports.AuditRange{FromIdx: 4, ToIdx: 2}); !errors.Is(err, embassyports.ErrInvalidState) {
			t.Fatalf("reversed range: %v", err)
		}

		allowTamper(t, db)
		if err := db.Exec("UPDATE embassy_audit_entries SET actor = 'mallory' WHERE idx = 3").Error; err != nil {
			t.Fatal(err)
		}
		rep, err = p.VerifyAuditIntegrity(ctx, embassyports.AuditRange{})
		if !errors.Is(err, embassyports.ErrIntegrityBroken) || rep.Valid || rep.FirstBrokenIdx == nil || *rep.FirstBrokenIdx != 3 {
			t.Fatalf("tampered verify: %+v %v", rep, err)
		}
	})
}
