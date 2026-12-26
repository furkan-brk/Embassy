package aiconfig

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelCatalogSelectsLocalByScopeAndCapability(t *testing.T) {
	first := ModelRegistration{
		ID: "first", Provider: "openai_compat", Model: "chat", Version: "v1",
		Location: ModelLocal, Workspace: "org-a", Product: "finter", Purposes: []string{"review"},
		Capabilities: []string{CapabilityChat},
	}
	tools := first
	tools.ID, tools.Version, tools.Capabilities = "tools", "v2", []string{CapabilityTools}
	cloud := tools
	cloud.ID, cloud.Location = "hosted", ModelCloud
	disabled := tools
	disabled.ID, disabled.Disabled = "disabled", true
	catalog, err := NewModelCatalog([]ModelRegistration{cloud, first, disabled, tools})
	if err != nil {
		t.Fatal(err)
	}
	request := ModelRequest{
		Caller: "service:finter", Workspace: "org-a", Product: "finter",
		Purpose: "review", DataClass: ModelDataPrivate, Capability: CapabilityTools,
	}
	got, err := catalog.SelectLocal(request)
	if err != nil || got.ID != "tools" || got.Version != "v2" {
		t.Fatalf("selected %+v, err %v", got, err)
	}
	got.Capabilities[0] = CapabilityChat
	got.Purposes[0] = "chat"
	if _, err := catalog.SelectLocal(request); err != nil {
		t.Fatalf("selection mutated the catalog: %v", err)
	}
	for _, change := range []func(*ModelRequest){
		func(r *ModelRequest) { r.Workspace = "org-b" },
		func(r *ModelRequest) { r.Product = "agent-tale" },
		func(r *ModelRequest) { r.Purpose = "chat" },
		func(r *ModelRequest) { r.Capability = CapabilityEmbed },
	} {
		other := request
		change(&other)
		if _, err := catalog.SelectLocal(other); !errors.Is(err, ErrNoModel) {
			t.Fatalf("selected model outside scope %+v: %v", other, err)
		}
	}
	request.DataClass = ""
	if _, err := catalog.SelectLocal(request); !errors.Is(err, ErrModelRequest) {
		t.Fatalf("missing data class returned %v", err)
	}
}

func TestModelCatalogRegistersWorkloadTypesAndValidatesMetadata(t *testing.T) {
	model := ModelRegistration{
		ID: "test", Provider: "test", Model: "test-model", Version: "1", Location: ModelLocal,
		Capabilities: []string{
			CapabilityChat, CapabilityTools, CapabilityEmbed, CapabilityRerank,
			CapabilityClassify, CapabilityPredict, CapabilityImage,
		},
	}
	if _, err := NewModelCatalog([]ModelRegistration{model}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewModelCatalog([]ModelRegistration{model, model}); err == nil {
		t.Fatal("duplicate registration accepted")
	}
	model.Version = ""
	if _, err := NewModelCatalog([]ModelRegistration{model}); err == nil {
		t.Fatal("unversioned registration accepted")
	}
}

func TestParseModelCatalogRejectsUnknownFieldsAndTrailingData(t *testing.T) {
	for _, raw := range []string{
		`null`,
		`[] []`,
		`[{"id":"test","provider":"test","model":"test","version":"1","location":"local","capabilities":["chat"],"workspce":"private"}]`,
	} {
		if _, err := ParseModelCatalog(raw); err == nil {
			t.Fatalf("invalid operator catalog accepted: %s", raw)
		}
	}
}

func TestCatalogRequiresExactCloudGrantAndPrefersLocal(t *testing.T) {
	cloud := ModelRegistration{
		ID: "hosted", Provider: "openai_compat", Model: "image", Version: "1",
		Location: ModelCloud, Capabilities: []string{CapabilityImage}, Workspace: "one",
		Product: "agent-tale", Purposes: []string{"sigil-image"}, CloudDataClasses: []ModelDataClass{ModelDataPrivate},
	}
	catalog, err := NewModelCatalog([]ModelRegistration{cloud})
	require.NoError(t, err)
	request := ModelRequest{
		Caller: "service:aipipeline", Workspace: "one", Product: "agent-tale", Purpose: "sigil-image",
		DataClass: ModelDataPrivate, Capability: CapabilityImage,
	}
	selected, err := catalog.Select(request)
	require.NoError(t, err)
	require.Equal(t, cloud.ID, selected.ID)
	for _, mutate := range []func(*ModelRequest){
		func(r *ModelRequest) { r.Workspace = "two" },
		func(r *ModelRequest) { r.Purpose = "other" },
		func(r *ModelRequest) { r.DataClass = ModelDataPublic },
		func(r *ModelRequest) { r.DataClass = ModelDataLocal },
	} {
		scope := request
		mutate(&scope)
		_, err := catalog.Select(scope)
		require.ErrorIs(t, err, ErrNoModel)
	}
	for _, product := range []string{"finter", "embassy"} {
		registration, scope := cloud, request
		registration.Product, scope.Product = product, product
		c, err := NewModelCatalog([]ModelRegistration{registration})
		require.NoError(t, err)
		_, err = c.Select(scope)
		require.ErrorIs(t, err, ErrNoModel)
	}
	local := cloud
	local.ID, local.Location, local.CloudDataClasses = "local", ModelLocal, nil
	catalog, err = NewModelCatalog([]ModelRegistration{cloud, local})
	require.NoError(t, err)
	selected, err = catalog.Select(request)
	require.NoError(t, err)
	require.Equal(t, local.ID, selected.ID)
	cloud.Workspace = ""
	_, err = NewModelCatalog([]ModelRegistration{cloud})
	require.Error(t, err)
}
