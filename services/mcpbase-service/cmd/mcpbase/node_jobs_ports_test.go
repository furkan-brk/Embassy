package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

func TestPendingNodeJobs(t *testing.T) {
	ctx, db := t.Context(), sqliteDB(t)
	_, err := embassydb.Migrate(ctx, db)
	require.NoError(t, err)
	jobs := &nodeJobs{jobs: &embassyjobs.JobsService{DB: db}}
	port := newFedPorts(nil, &jobs)
	for i := 1; i <= 180; i++ {
		id := strconv.Itoa(i)
		row := models.EmbassyJob{Direction: models.EmbassyJobIn, JobID: &id, State: models.EmbassyJobWaitingApproval}
		switch i {
		case 126:
			row.WorkflowID = "node-task:reject:0:123"
		case 127:
			row.WorkflowID = "node-reject"
		case 128:
			row.WorkflowID = "node-approve"
		case 129:
			row.State = models.EmbassyJobAccepted
		case 130:
			row.DecidedBy = "officer"
		default:
			if i > 130 {
				row.Direction = models.EmbassyJobOut
				row.State = models.EmbassyJobSubmitted
			}
		}
		require.NoError(t, db.Create(&row).Error)
	}
	summary, err := port.PendingJobs(ctx, "actor", 0, 0, true)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"pending_count": int64(125)}, summary)
	var before uint
	next := uint(125)
	for _, size := range []int{50, 50, 25} {
		page, err := port.PendingJobs(ctx, "actor", before, 50, false)
		require.NoError(t, err)
		require.Equal(t, int64(125), page["pending_count"])
		rows := page["jobs"].([]embassyjobs.JobView)
		require.Len(t, rows, size)
		for _, row := range rows {
			require.Equal(t, next, row.ID)
			next--
		}
		before = page["next_before"].(uint)
	}
	require.Zero(t, before)
	require.Zero(t, next)
}

func TestNodeJobsWalletCursorAndPolicy(t *testing.T) {
	ctx, db := t.Context(), sqliteDB(t)
	_, err := embassydb.Migrate(ctx, db)
	require.NoError(t, err)
	jobs := &nodeJobs{jobs: &embassyjobs.JobsService{DB: db}}
	port := newFedPorts(nil, &jobs)
	actor := common.HexToAddress("0xabcdef").Hex()
	peer := common.HexToAddress("0x1234").Hex()
	for _, wallet := range []string{actor, peer, actor} {
		row := models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peer, State: models.EmbassyJobSubmitted, RequesterWallet: strings.ToLower(wallet)}
		require.NoError(t, db.Create(&row).Error)
	}
	_, err = port.ListJobs(ctx, "", "out", 0, 1)
	require.Error(t, err)
	first, err := port.ListJobs(ctx, actor, "out", 0, 1)
	require.NoError(t, err)
	require.Equal(t, uint(3), first["next_before"])
	second, err := port.ListJobs(ctx, actor, "out", 3, 1)
	require.NoError(t, err)
	require.Equal(t, uint(0), second["next_before"])
	require.Equal(t, uint(1), second["jobs"].([]embassyjobs.JobView)[0].ID)
	_, err = port.Job(ctx, actor, 2)
	require.Error(t, err)

	rule := map[string]any{"peer": "*", "tool": "tools/echo", "mode": "auto"}
	_, err = port.PutPolicy(ctx, actor, rule)
	require.Error(t, err)
	rule["mode"] = "deny"
	saved, err := port.PutPolicy(ctx, actor, rule)
	require.NoError(t, err)
	id := saved["policy"].(*models.EmbassyToolPolicy).ID
	rule["mode"] = "approve"
	rule["peer"] = peer
	_, err = port.PutPolicy(ctx, actor, rule)
	require.NoError(t, err)
	input := embassyjobs.PolicyInput{From: common.HexToAddress(peer), Tool: "tools/echo"}
	policy := &embassyjobs.DBPolicy{DB: db}
	decision, err := policy.Decide(ctx, input)
	require.NoError(t, err)
	require.Equal(t, embassyjobs.DecisionReject, decision.Action)
	_, err = port.DeletePolicy(ctx, actor, id)
	require.NoError(t, err)
	decision, err = policy.Decide(ctx, input)
	require.NoError(t, err)
	require.Equal(t, embassyjobs.DecisionRequireApproval, decision.Action)
	listed, err := port.ListPolicies(ctx)
	require.NoError(t, err)
	require.Len(t, listed["policies"], 1)
}
