package nodelicense

import (
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func fixture(t *testing.T) ([]Module, []Package, Contract, ed25519.PrivateKey) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	modules := []Module{
		{Code: "at.agents", Product: "agent-tale"},
		{Code: "ft.business", Product: "finter", Requires: []string{"at.agents"}},
		{Code: "em.tools", Product: "embassy"},
	}
	packages := []Package{
		{ID: "custom", Revision: 1, Grants: []Grant{
			{Module: "ft.business", Mode: Full, StartsAt: start, Limits: map[string]int64{"businesses": 2}},
			{Module: "at.agents", Mode: Internal, InternalProduct: "finter", StartsAt: start},
		}},
		{ID: "custom", Revision: 2, Grants: []Grant{{Module: "em.tools", Mode: Full, StartsAt: start}}},
	}
	contract := Contract{
		Identity: Identity{OrganizationID: "org", NodeID: "istanbul"}, LicenseID: "lic-1", Revision: 1,
		PackageID: "custom", PackageRevision: 1, Platform: Subscription{PurchasedVersion: "4.0.0"},
	}
	return modules, packages, contract, key
}

func TestIssuesIndependentSignedFilesForTwoNodes(t *testing.T) {
	modules, packages, istanbul, key := fixture(t)
	ankara := istanbul
	ankara.NodeID, ankara.LicenseID, ankara.PackageRevision = "ankara", "lic-2", 2
	trusted := map[string]ed25519.PublicKey{"issuer": key.Public().(ed25519.PublicKey)}
	first, err := Issue(modules, packages, istanbul, "issuer", key)
	require.NoError(t, err)
	second, err := Issue(modules, packages, ankara, "issuer", key)
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	a, err := Verify(first, istanbul.Identity, trusted)
	require.NoError(t, err)
	require.Len(t, a.Modules, 2)
	require.Equal(t, Internal, a.Modules[0].Mode)
	require.Equal(t, "finter", a.Modules[0].InternalProduct)
	require.EqualValues(t, 2, a.Modules[1].Limits["businesses"])
	b, err := Verify(second, ankara.Identity, trusted)
	require.NoError(t, err)
	require.Len(t, b.Modules, 1)
	require.Equal(t, "em.tools", b.Modules[0].Module)
	_, err = Verify(second, istanbul.Identity, trusted)
	require.ErrorIs(t, err, ErrIdentity)

	// Catalogue and package edits cannot mutate already-issued files.
	packages[0].Grants = nil
	modules[1].Requires = nil
	unchanged, err := Verify(first, istanbul.Identity, trusted)
	require.NoError(t, err)
	require.Equal(t, a, unchanged)
}

func TestIssueRejectsMissingOrMismatchedDependencies(t *testing.T) {
	modules, packages, c, key := fixture(t)
	c.Overrides = []Grant{{Module: "at.agents", Mode: Disabled}}
	_, err := Issue(modules, packages, c, "issuer", key)
	require.ErrorContains(t, err, "requires compatible \"at.agents\"")
	c.Overrides = []Grant{{Module: "at.agents", Mode: Internal, InternalProduct: "embassy", StartsAt: packages[0].Grants[0].StartsAt}}
	_, err = Issue(modules, packages, c, "issuer", key)
	require.ErrorContains(t, err, "requires compatible \"at.agents\"")
	c.Overrides = nil
	c.PackageRevision++
	packages = packages[:1]
	_, err = Issue(modules, packages, c, "issuer", key)
	require.ErrorContains(t, err, "package revision")
}

func TestVerifyRejectsTamperedLicense(t *testing.T) {
	modules, packages, c, key := fixture(t)
	raw, err := Issue(modules, packages, c, "issuer", key)
	require.NoError(t, err)
	var file envelope
	require.NoError(t, json.Unmarshal(raw, &file))
	file.Payload = []byte(strings.Replace(string(file.Payload), "lic-1", "lic-9", 1))
	raw, err = json.Marshal(file)
	require.NoError(t, err)
	_, err = Verify(raw, c.Identity, map[string]ed25519.PublicKey{"issuer": key.Public().(ed25519.PublicKey)})
	require.ErrorIs(t, err, ErrSignature)
}
