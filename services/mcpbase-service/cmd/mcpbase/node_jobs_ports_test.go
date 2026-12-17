package main

import (
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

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
