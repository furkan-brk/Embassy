// Mirrors active outgoing links into toolsets, so agents can call a
// partner's tools.

package embassyjobs

// peer_toolsets.go mirrors every Active outbound federation link as a
// ToolSet{Kind: "embassy_peer"} (E9 #A1), so an agent, a Legend node or the
// assistant can call a linked node's tools through the same grant / quota /
// MCP surface as any other toolset. This worker owns the links, so it owns the
// rows; embassy-service executes them (embassy/peer_toolset.go).
//
// The remote node's tool schemas are not visible from here — only the names the
// link scope allows — so each peer toolset has two generic tools rather than
// one per remote tool. A link that is no longer Active deactivates its tools
// (the jobs API refuses the call anyway; this makes the tool disappear).

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

const (
	peerBaseScheme = "embassy-peer://"
	toolCallRemote = "call_remote_tool"
	toolGetJob     = "get_remote_job"
	// How many remote tool names are spelled out in the tool description; a
	// longer scope is summarised so a huge list cannot bloat every prompt.
	peerDescribeMax = 40

	callRemoteSchema = `{"type":"object","properties":{` +
		`"tool":{"type":"string","description":"remote tool as <toolset>/<tool>"},` +
		`"args":{"type":"object","description":"arguments for that remote tool"}},` +
		`"required":["tool"]}`
	getJobSchema = `{"type":"object","properties":{` +
		`"job_id":{"type":"integer","description":"job id returned by call_remote_tool"}},` +
		`"required":["job_id"]}`
)

// peerToolSetSlug is derived from the FULL address: a short prefix could be
// vanity-mined to claim another node's slug.
func peerToolSetSlug(peer string) string {
	return "peer-" + strings.ToLower(strings.TrimPrefix(peer, "0x"))
}

// SyncPeerToolSets makes the peer toolsets match the current links. Safe to run
// repeatedly; never touches a toolset that is not of Kind "embassy_peer".
func (s *LinksService) SyncPeerToolSets(ctx context.Context) error {
	links, err := s.List(ctx)
	if err != nil {
		return err
	}
	active := map[string]LinkView{} // slug → link
	for _, l := range links {
		if l.Direction == LinkOut && l.State == "active" && common.IsHexAddress(l.Peer) {
			active[peerToolSetSlug(l.Peer)] = l
		}
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for slug, l := range active {
			if err := s.upsertPeerToolSet(tx, slug, l); err != nil {
				return err
			}
		}
		// Deactivate peer toolsets whose link is gone.
		var existing []models.ToolSet
		if err := tx.Where("kind = ?", models.ToolSetKindEmbassyPeer).Find(&existing).Error; err != nil {
			return err
		}
		for _, ts := range existing {
			if _, ok := active[ts.Slug]; ok {
				continue
			}
			if err := setPeerToolSetActive(tx, &ts, false); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *LinksService) upsertPeerToolSet(tx *gorm.DB, slug string, l LinkView) error {
	name := "Remote node " + shortHex(l.Peer)
	if l.PeerName != "" {
		name = "Remote node " + l.PeerName
	}
	desc := "Tools on the linked remote Agent Tale node " + l.Peer +
		", reached over the chain: the remote operator's policy and approval apply, so a call can take a while."

	var ts models.ToolSet
	err := tx.Where("slug = ?", slug).Take(&ts).Error
	switch {
	case err == nil:
		if ts.Kind != models.ToolSetKindEmbassyPeer {
			log.Printf("[embassyjobs] peer toolset: slug %q is taken by a %q toolset — skipped", slug, ts.Kind)
			return nil
		}
		if ts.Name != name || ts.Description != desc || ts.Status != "active" || ts.SpendCost != 0 {
			if err := tx.Model(&ts).Updates(map[string]any{
				"name": name, "description": desc, "status": "active", "spend_cost": 0,
			}).Error; err != nil {
				return err
			}
		}
	case err == gorm.ErrRecordNotFound:
		ts = models.ToolSet{
			Slug: slug, Name: name, Description: desc,
			OwnerWallet: s.Self.Hex(), BaseURL: peerBaseScheme + l.Peer,
			Kind: models.ToolSetKindEmbassyPeer, AuthType: "none",
			Visibility: "published", Status: "active", RevisionID: 1,
		}
		if err := tx.Create(&ts).Error; err != nil {
			return err
		}
		// Federation between institutions is free (ADR K13). Create cannot say
		// so: ToolSet.SpendCost carries `default:1`, which GORM applies to a
		// zero value — so a peer toolset would silently charge its callers.
		if err := tx.Model(&ts).Update("spend_cost", 0).Error; err != nil {
			return err
		}
	default:
		return err
	}
	return syncPeerToolDefs(tx, &ts, describeCallRemote(l.EffectiveTools))
}

func syncPeerToolDefs(tx *gorm.DB, ts *models.ToolSet, callDesc string) error {
	want := []models.ToolDef{
		{ToolSetID: ts.ID, Name: toolCallRemote, Description: callDesc, InputSchema: callRemoteSchema, Status: "active"},
		{ToolSetID: ts.ID, Name: toolGetJob,
			Description: "Check a remote job started with call_remote_tool that was still running (for example waiting for the remote operator's approval).",
			InputSchema: getJobSchema, Status: "active"},
	}
	for _, w := range want {
		var d models.ToolDef
		err := tx.Where("tool_set_id = ? AND name = ?", ts.ID, w.Name).Take(&d).Error
		switch {
		case err == nil:
			if d.Description != w.Description || d.Status != "active" || d.InputSchema != w.InputSchema {
				if err := tx.Model(&d).Updates(map[string]any{
					"description": w.Description, "status": "active", "input_schema": w.InputSchema,
				}).Error; err != nil {
					return err
				}
			}
		case err == gorm.ErrRecordNotFound:
			if err := tx.Create(&w).Error; err != nil {
				return err
			}
		default:
			return err
		}
	}
	return nil
}

func setPeerToolSetActive(tx *gorm.DB, ts *models.ToolSet, on bool) error {
	st := "active"
	if !on {
		st = "inactive"
	}
	if ts.Status != st {
		if err := tx.Model(ts).Update("status", st).Error; err != nil {
			return err
		}
	}
	return tx.Model(&models.ToolDef{}).Where("tool_set_id = ?", ts.ID).Update("status", st).Error
}

func describeCallRemote(effective []string) string {
	base := "Call a tool on the linked remote node. Pass tool as <toolset>/<tool> and its arguments in args. " +
		"If the remote operator has not answered yet you get a job id: poll it with get_remote_job."
	if len(effective) == 0 {
		return base + " The allowed tool list is not known on this node; the remote node refuses anything outside its link scope."
	}
	names := append([]string(nil), effective...)
	sort.Strings(names)
	more := ""
	if len(names) > peerDescribeMax {
		more = fmt.Sprintf(" (and %d more)", len(names)-peerDescribeMax)
		names = names[:peerDescribeMax]
	}
	return base + " Allowed tools: " + strings.Join(names, ", ") + more + "."
}

func shortHex(a string) string {
	if len(a) > 12 {
		return a[:6] + "…" + a[len(a)-4:]
	}
	return a
}

// RunPeerToolSetSync keeps the peer toolsets current until ctx ends: once at
// start, then every interval (links change on chain events, not on a request
// this worker sees, so polling the mirror is the simplest correct trigger).
func (s *LinksService) RunPeerToolSetSync(ctx context.Context, every time.Duration) {
	if every <= 0 {
		every = 30 * time.Second
	}
	run := func() {
		if err := s.SyncPeerToolSets(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[embassyjobs] peer toolset sync: %v", err)
		}
	}
	run()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}
