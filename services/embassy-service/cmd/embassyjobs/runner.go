package main

import (
	"context"
	"encoding/json"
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
	res, err := r.exec.Call(ctx, ts, defs, ts.OwnerWallet, "embassy-inbound", tool, args, 0)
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
