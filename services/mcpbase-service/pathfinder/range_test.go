package pathfinder

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
)

// F-MCP-08 / NFR-X7: a scan range must lie inside ALLOWED_TOOL_CIDRS; the
// refusal comes before any packet, and the container runtime needs the
// node's opt-in.
func TestRunRequest_RangesInsideAllowList(t *testing.T) {
	guard := netguard.New([]string{"10.20.0.0/16", "127.0.0.1/32"}).WithStrictAllowList()
	e := New(Config{Ports: []int{1}}, guard)
	for _, c := range []string{"10.0.0.0/8", "192.168.1.0/24", "10.21.0.0/24", "169.254.169.254", "not-a-cidr"} {
		if _, err := e.RunRequest(context.Background(), Request{CIDRs: []string{c}}); !errors.Is(err, embassyports.ErrRangeNotAllowed) {
			t.Errorf("%s: %v", c, err)
		}
	}
	if err := e.CheckRanges([]string{"10.20.4.0/24", "127.0.0.1"}); err != nil {
		t.Fatalf("allowed ranges refused: %v", err)
	}
	if _, err := e.RunRequest(context.Background(), Request{CIDRs: []string{"127.0.0.1/32"}}); err != nil {
		t.Fatalf("allowed scan: %v", err)
	}
	if _, err := e.RunRequest(context.Background(), Request{Docker: true}); !errors.Is(err, ErrDockerOff) {
		t.Fatalf("docker without opt-in: %v", err)
	}
	if _, err := e.RunRequest(context.Background(), Request{}); err == nil {
		t.Fatal("empty request scanned something")
	}
}

func TestAsCIDR(t *testing.T) {
	for in, want := range map[string]string{"10.0.0.5": "10.0.0.5/32", "fd00::1": "fd00::1/128", "10.0.0.0/24": "10.0.0.0/24"} {
		if got := AsCIDR(in); got != want {
			t.Errorf("AsCIDR(%q) = %q, want %q", in, got, want)
		}
	}
}
