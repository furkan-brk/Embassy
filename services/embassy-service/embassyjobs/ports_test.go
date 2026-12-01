package embassyjobs

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

type mapScopes map[string][]string // "from>to@v" -> tools

func (m mapScopes) EffectiveScope(_ context.Context, from, to common.Address, v uint32) ([]string, error) {
	return m[from.Hex()+">"+to.Hex()+"@"+string(rune('0'+v))], nil
}

func TestScopeVerifier_UsesTheJobsLinkVersionAndDirection(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	jobs := embassydb.NewJobs(db)
	in, out := "11", "22"
	require.NoError(t, jobs.Create(ctx, &models.EmbassyJob{Direction: models.EmbassyJobIn, JobID: &in, Peer: peerB.Hex(), State: "x", LinkVersion: 1}))
	require.NoError(t, jobs.Create(ctx, &models.EmbassyJob{Direction: models.EmbassyJobOut, JobID: &out, Peer: peerB.Hex(), State: "x", LinkVersion: 2}))
	v := &ScopeVerifier{DB: db, Self: selfA, Scopes: mapScopes{
		peerB.Hex() + ">" + selfA.Hex() + "@1": {"crm/get"},
		peerB.Hex() + ">" + selfA.Hex() + "@2": {"crm/get", "crm/put"},
		selfA.Hex() + ">" + peerB.Hex() + "@2": {"wms/stock"},
	}}
	check := func(sc embassyports.CallerContext, tool string, want bool) {
		t.Helper()
		got, err := v.IsToolInScope(ctx, sc, tool)
		require.NoError(t, err)
		require.Equal(t, want, got.InScope, "%+v %s", sc, tool)
		require.Equal(t, want, got.Reason == "", "a refusal carries a reason: %+v", got)
	}
	check(embassyports.CallerContext{JobID: in}, "crm/get", true)
	check(embassyports.CallerContext{JobID: in}, "crm/put", false) // granted only at v2
	check(embassyports.CallerContext{JobID: out}, "wms/stock", true)
	check(embassyports.CallerContext{JobID: out}, "crm/get", false) // other direction
	check(embassyports.CallerContext{JobID: in, PeerWallet: selfA.Hex()}, "crm/get", false)

	_, err := v.IsToolInScope(ctx, embassyports.CallerContext{}, "crm/get")
	require.ErrorIs(t, err, ErrScopeNeedsJob)
	_, err = v.IsToolInScope(ctx, embassyports.CallerContext{JobID: "99"}, "crm/get")
	require.True(t, errors.Is(err, embassyports.ErrNotFound))
}
