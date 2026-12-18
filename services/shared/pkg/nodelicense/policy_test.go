package nodelicense

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestModuleExpiryAllowsAuthorizedReadsAndExportOnly(t *testing.T) {
	end := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	now := end.Add(-time.Nanosecond)
	from := end.Add(-time.Hour)
	l := License{Modules: []Entitlement{
		{Grant: Grant{Module: FinterCampaign, Mode: Full, StartsAt: from, EndsAt: &end}},
		{Grant: Grant{Module: FinterBusiness, Mode: Full, StartsAt: from}},
		{Grant: Grant{Module: AgentWorkspace, Mode: Internal, StartsAt: from, InternalProduct: "finter", EndsAt: &end}},
	}}
	g := NewGuard(func() (License, error) { return l, nil }, func() time.Time { return now })
	require.NoError(t, g.Check(FinterCampaign, Change))
	require.NoError(t, g.CheckService(AgentWorkspace, Change, "finter"))
	require.ErrorIs(t, g.CheckService(AgentWorkspace, Read, "embassy"), ErrDenied)
	require.ErrorIs(t, g.Check(AgentWorkspace, Read), ErrDenied)
	now = end
	require.NoError(t, g.Check(FinterCampaign, Read))
	require.NoError(t, g.Check(FinterCampaign, Export))
	require.ErrorIs(t, g.Check(FinterCampaign, Change), ErrDenied)
	require.NoError(t, g.Check(FinterBusiness, Change))
	require.NoError(t, g.CheckService(AgentWorkspace, Read, "finter"))
	require.ErrorIs(t, g.CheckService(AgentWorkspace, Change, "finter"), ErrDenied)
	visible, err := g.VisibleProducts([]string{"agent-tale", "finter", "embassy"})
	require.NoError(t, err)
	require.Equal(t, []string{"finter"}, visible)
}

func TestPolicyFromEnvReloadsSignedRenewalsAndFailsClosed(t *testing.T) {
	modules, packages, c, key := fixture(t)
	d := t.TempDir()
	active, trust := filepath.Join(d, "active"), filepath.Join(d, "trust")
	public := map[string]ed25519.PublicKey{"issuer": key.Public().(ed25519.PublicKey)}
	keys, err := json.Marshal(public)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(trust, keys, 0600))
	env := map[string]string{
		"NODE_LICENSE_FILE": active, "NODE_LICENSE_TRUST_FILE": trust,
		"NODE_LICENSE_ORGANIZATION": c.OrganizationID, "PLATFORM_NODE_ID": c.NodeID,
	}
	guard := FromEnv(func(key string) string { return env[key] })
	require.ErrorIs(t, guard.Check(FinterBusiness, Read), ErrUnavailable)
	store := Store{Path: active, Node: c.Identity, Trusted: public}
	install := func() {
		raw, err := Issue(modules, packages, c, "issuer", key)
		require.NoError(t, err)
		_, err = store.Activate(raw)
		require.NoError(t, err)
	}
	install()
	require.NoError(t, guard.Check(FinterBusiness, Change))
	require.NoError(t, guard.CheckService(AgentRuntime, Change, "finter"))
	require.ErrorIs(t, guard.Check(AgentRuntime, Read), ErrDenied)
	c.Revision, c.PackageRevision = 2, 2
	install()
	require.ErrorIs(t, guard.Check(FinterBusiness, Read), ErrDenied)
	require.NoError(t, guard.Check(EmbassyTools, Change))
	require.NoError(t, os.WriteFile(active, []byte("tampered"), 0600))
	require.ErrorIs(t, guard.Check(EmbassyTools, Read), ErrUnavailable)
	require.ErrorIs(t, guard.Check(EmbassyTools, Change), ErrUnavailable)
}
