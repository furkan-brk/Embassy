// Sends link writes through the node's own signer queue.

package embassyjobs

import (
	"context"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/google/uuid"
)

// NodeLinkChain is LinkChain on an on-prem node (F-FED-12/13): the link
// write is a task on the node's single-signer queue, and LinkWrite waits for
// its outcome the way chaintq.Client.LinkWrite waits for LinkWorkflow, with
// the same *chaintq.LinkError types, so LinksService (prechecks, scope lists,
// audit) is shared with the platform unchanged.
type NodeLinkChain struct {
	Queue NodeChain
	// Wait bounds how long LinkWrite waits for the task (default 2 min); a
	// timeout is ErrLinkWaitTimeout, i.e. "pending", like on the platform.
	Wait time.Duration
	Poll time.Duration // default 500 ms
}

var linkOps = map[string]string{
	chaintq.LinkOpPropose:       chaintq.JobsOpLinkPropose,
	chaintq.LinkOpAccept:        chaintq.JobsOpLinkAccept,
	chaintq.LinkOpCounter:       chaintq.JobsOpLinkCounter,
	chaintq.LinkOpAcceptCounter: chaintq.JobsOpLinkAcceptCounter,
	chaintq.LinkOpReject:        chaintq.JobsOpLinkReject,
	chaintq.LinkOpRevoke:        chaintq.JobsOpLinkRevoke,
	chaintq.LinkOpGrant:         chaintq.JobsOpLinkGrant,
}

// LinkWrite implements LinkChain.
func (c *NodeLinkChain) LinkWrite(ctx context.Context, in chaintq.LinkOpInput) (chaintq.TxResult, error) {
	op, ok := linkOps[in.Op]
	if !ok {
		return chaintq.TxResult{}, &chaintq.LinkError{Type: chaintq.ErrTypeEmbassyBadScope, Msg: "unknown link op " + in.Op}
	}
	id, err := c.Queue.SubmitLinkOrJob(ctx, chaintq.JobsWriteInput{Op: op, Peer: in.Peer, From: in.From, To: in.To,
		ScopeHash: in.ScopeHash}, uuid.NewString())
	if err != nil {
		return chaintq.TxResult{}, fmt.Errorf("queue link write: %w", err)
	}
	wait, poll := c.Wait, c.Poll
	if wait <= 0 {
		wait = 2 * time.Minute
	}
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	deadline := time.Now().Add(wait)
	for {
		t, err := c.Queue.TaskStatus(ctx, id)
		if err != nil {
			return chaintq.TxResult{}, err
		}
		switch t.Status {
		case "confirmed":
			return chaintq.TxResult{TxHash: t.TxHash}, nil
		case "reverted", "failed":
			typ, msg := chaintq.JobsTaskOutcome(t)
			return chaintq.TxResult{}, &chaintq.LinkError{Type: typ, Msg: msg, TxHash: t.TxHash}
		}
		if time.Now().After(deadline) {
			return chaintq.TxResult{}, &chaintq.LinkError{Type: chaintq.ErrLinkWaitTimeout, Msg: "link write still pending", TxHash: t.TxHash}
		}
		select {
		case <-ctx.Done():
			return chaintq.TxResult{}, ctx.Err()
		case <-time.After(poll):
		}
	}
}
