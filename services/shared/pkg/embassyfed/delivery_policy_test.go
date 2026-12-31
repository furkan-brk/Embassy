package embassyfed

import (
	"context"
	"strings"
	"testing"
)

func TestInboundPolicyBeforeSettlement(t *testing.T) {
	a, b, _, _, id, _ := activeAgreement(t, 3)
	ctx := context.Background()
	if err := a.svc.cfg.DB.Exec("UPDATE embassy_report_agreements SET cond_max_bytes=3").Error; err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"csv", "json"} {
		msg := lastReportMessage(t, b, id, "policy-"+format, "0x"+strings.Repeat("12", 32), []byte("1234"))
		msg.Body = []byte(strings.Replace(string(msg.Body), "json", format, 1))
		reason, err := a.svc.onReportDeliver(ctx, msg)
		want := "format"
		if format == "json" {
			want = "limit"
		}
		if err != nil || !strings.Contains(reason, want) {
			t.Fatalf("%s: %q %v", format, reason, err)
		}
	}
}
