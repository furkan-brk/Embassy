// Runs an approved inbound job on the local tool executor and logs it as
// "embassy-inbound".

package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/agenttale/embassy-service/embassy"
)

// executorRunner is the embassyjobs.LocalToolRunner over embassy-service's
// Executor (same module — no cross-service import). An inbound job runs as
// the toolset OWNER: the spend gate charges only non-owners, and an inbound
// job is this node serving its own tool under a link it agreed to, not a
// local user spending credits. The call is logged with source
// "embassy-inbound" so the audit trail tells the two apart.
type executorRunner struct {
	svc  *embassy.Service
	exec *embassy.Executor
}

func (r *executorRunner) RunTool(ctx context.Context, slug, tool string, args map[string]any) ([]byte, bool, error) {
	ts, defs, err := r.svc.GetBySlug(slug)
	if err != nil {
		return nil, false, err
	}
	// A peer toolset forwards to ANOTHER node. An inbound job must never reach
	// it: a peer could otherwise use this node as a relay, spending this
	// node's links and gas on its behalf. (This process also has no
	// PeerCaller, so the call would fail anyway — this makes the refusal
	// explicit rather than incidental.)
	if ts.Kind == embassy.KindEmbassyPeer {
		return nil, false, errors.New("remote node toolsets cannot be run by an inbound job")
	}
	res, err := r.exec.Call(ctx, ts, defs, ts.OwnerWallet, embassy.SourceEmbassyInbound, tool, args, 0)
	if err != nil {
		return nil, false, err
	}
	var text []string
	for _, c := range res.Content {
		if c.Text != "" {
			text = append(text, c.Text)
		}
	}
	joined := strings.Join(text, "\n")
	if json.Valid([]byte(joined)) {
		return []byte(joined), !res.IsError, nil
	}
	out, err := json.Marshal(joined)
	return out, !res.IsError, err
}
