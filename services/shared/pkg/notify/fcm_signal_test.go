package notify

import (
	"errors"
	"testing"
)

// F-GW-10: the health alarm push carries only {type, count}; unknown
// types and extra keys are refused.
func TestSignalPayloads_ZeroData(t *testing.T) {
	p, err := NewSignalPayload(PushTypeHealthAlarm, 2)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := p.MarshalZeroDataBody()
	if err != nil || string(raw) != `{"type":"health_alarm","count":2}` {
		t.Fatalf("body %s %v", raw, err)
	}
	if _, err := NewSignalPayload("report_ready", 1); !errors.Is(err, ErrPayloadContainsData) {
		t.Fatalf("unknown type: %v", err)
	}
	if err := ValidateZeroDataBody([]byte(`{"type":"health_alarm","count":1,"component":"rpc"}`)); !errors.Is(err, ErrPayloadContainsData) {
		t.Fatalf("extra key: %v", err)
	}
	if _, err := NewSignalPayload(PushTypeHealthAlarm, 0); !errors.Is(err, ErrInvalidPendingCount) {
		t.Fatalf("zero count: %v", err)
	}
}
