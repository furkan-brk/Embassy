package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	catalogDir = "../../dev/deployment/catalog"
	composeDir = "../../dev/deployment/targets/compose"
	envFile    = "../../dev/deployment/env/example.env"
)

func loadTestCatalog(t *testing.T) (map[string]component, *profilesFile) {
	t.Helper()
	comps, err := loadComponents(filepath.Join(catalogDir, "components.yaml"))
	if err != nil {
		t.Fatalf("components.yaml: %v", err)
	}
	profs, err := loadProfiles(filepath.Join(catalogDir, "profiles.yaml"))
	if err != nil {
		t.Fatalf("profiles.yaml: %v", err)
	}
	return comps, profs
}

func selectFor(t *testing.T, comps map[string]component, profs *profilesFile, name string) map[string]bool {
	t.Helper()
	wanted, excluded, err := profileComponents(profs, name)
	if err != nil {
		t.Fatalf("profile %q: %v", name, err)
	}
	sel, err := resolve(comps, wanted, excluded)
	if err != nil {
		t.Fatalf("resolve %q: %v", name, err)
	}
	if err := validate(comps, sel); err != nil {
		t.Fatalf("validate %q: %v", name, err)
	}
	return sel
}

// Every profile resolves + validates, and every component it selects has a
// compose fragment on disk.
func TestAllProfilesResolveAndHaveFragments(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for name := range profs.Profiles {
		sel := selectFor(t, comps, profs, name)
		if len(sel) == 0 {
			t.Errorf("profile %q selected nothing", name)
		}
		for id := range sel {
			p := filepath.Join(composeDir, "components", id+".yaml")
			if _, err := os.Stat(p); err != nil {
				t.Errorf("profile %q needs %s but it is missing: %v", name, p, err)
			}
		}
	}
}

// The filtered .env must not leave any fragment-referenced var unlisted.
func TestEnvFilterCoversFragmentRefs(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, prof := range []string{"embassy-two-node"} {
		sel := selectFor(t, comps, profs, prof)
		frags, err := loadFragments(composeDir, sel)
		if err != nil {
			t.Fatalf("%s: load fragments: %v", prof, err)
		}
		base, err := loadYAMLMap(filepath.Join(composeDir, "base.yaml"))
		if err != nil {
			t.Fatalf("base.yaml: %v", err)
		}
		out := filepath.Join(t.TempDir(), ".env")
		if err := writeEnv(out, envFile, frags, base); err != nil {
			t.Fatalf("%s: writeEnv: %v", prof, err)
		}
		b, _ := os.ReadFile(out)
		// Report only variable names (the lines after writeEnv's "missing
		// from" header), never the file's values.
		missing := false
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "missing from") {
				missing = true
				continue
			}
			if missing && line != "" {
				name := strings.TrimSpace(strings.TrimPrefix(line, "#"))
				t.Errorf("%s: unresolved var: %s", prof, strings.SplitN(name, "=", 2)[0])
			}
		}
	}
}

// An `extends` chain deeper than one level is rejected.
func TestExtendsRejectsNesting(t *testing.T) {
	pf := &profilesFile{Profiles: map[string]profile{
		"a": {Components: []string{"postgres"}},
		"b": {Extends: "a", Components: []string{"minio"}},
		"c": {Extends: "b"},
	}}
	if _, _, err := profileComponents(pf, "c"); err == nil {
		t.Error("expected nested extends to be rejected")
	}
}

func TestEmbassyAgreementRunnerOnProviderOnly(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, prof := range []string{"embassy-two-node", "embassy-node-b-prod", "embassy-node-a-prod", "embassy-node-c-prod"} {
		t.Run(prof, func(t *testing.T) {
			sel := selectFor(t, comps, profs, prof)
			frags, err := loadFragments(composeDir, sel)
			if err != nil {
				t.Fatal(err)
			}
			for name, svc := range buildServices(frags, sel) {
				if name != "embassy-node-a" && name != "embassy-node-b" && name != "embassy-node-c" {
					continue
				}
				var flags []string
				var requester []string
				for _, raw := range svc.(map[string]interface{})["environment"].([]interface{}) {
					if v := raw.(string); strings.HasPrefix(v, "EMBASSY_REQUESTER_ONLY=") {
						requester = append(requester, v)
					}
					if v := raw.(string); strings.HasPrefix(v, "EMBASSY_AGREEMENT_RUNNER=") {
						flags = append(flags, v)
					}
				}
				var want []string
				var wantRequester []string
				if name == "embassy-node-b" {
					want = []string{"EMBASSY_AGREEMENT_RUNNER=${EMBASSY_AGREEMENT_RUNNER:-true}"}
				} else {
					wantRequester = []string{"EMBASSY_REQUESTER_ONLY=true"}
				}
				if !slices.Equal(requester, wantRequester) {
					t.Errorf("%s requester setting = %v, want %v", name, requester, wantRequester)
				}
				if !slices.Equal(flags, want) {
					t.Errorf("%s runner setting = %v, want %v", name, flags, want)
				}
			}
		})
	}
}

// F-FND-08: the two-node Embassy demo renders without the platform stack,
// under its own compose project, with node A and node B on separate
// internal networks that meet only on peer-net.
func TestEmbassyTwoNodeProfile(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	sel := selectFor(t, comps, profs, "embassy-two-node")
	for _, want := range []string{"embassy-node-a", "embassy-node-b", "wms-sim", "ollama", "hardhat"} {
		if !sel[want] {
			t.Errorf("missing %s", want)
		}
	}
	for _, not := range []string{"postgres", "temporal", "apisix", "redis", "core-service"} {
		if sel[not] {
			t.Errorf("%s must not be in the demo", not)
		}
	}
	if profs.Profiles["embassy-two-node"].ProjectName != "agent-tale-embassy" {
		t.Error("the demo must use its own compose project name")
	}

	frags, err := loadFragments(composeDir, sel)
	if err != nil {
		t.Fatal(err)
	}
	services := buildServices(frags, sel)
	nets := func(svc string) map[string]bool {
		out := map[string]bool{}
		raw, _ := services[svc].(map[string]interface{})["networks"].(map[string]interface{})
		for n := range raw {
			out[n] = true
		}
		return out
	}
	a, b := nets("embassy-node-a"), nets("embassy-node-b")
	if chat := nets("ollama-a"); !chat["net-a"] || !chat["chat-a-download"] || len(chat) != 2 || nets("ollama")["net-a"] {
		t.Fatalf("chat model networks must be isolated: %v", chat)
	}
	if !a["net-a"] || a["net-b"] || !b["net-b"] || b["net-a"] || !a["peer-net"] || !b["peer-net"] {
		t.Fatalf("network isolation wrong: node-a %v, node-b %v", a, b)
	}
	if w := nets("wms-sim"); !w["net-b"] || !w["wms-data"] || len(w) != 2 {
		t.Fatalf("wms-sim must sit only on node B's network and its database's: %v", w)
	}
	for svc := range services {
		if nets(svc)["wms-data"] && !slices.Contains([]string{"wms-sim", "wms-db", "wms-db-init"}, svc) {
			t.Errorf("%s can reach the WMS database", svc)
		}
	}
	// The Docker socket stays behind the filter, which only the sandbox service
	// can reach; the sandbox service answers node B alone.
	reach := map[string][]string{"sandbox-net": {"embassy-node-b", "embassy-sandbox"}, "sandbox-control": {"embassy-sandbox", "embassy-sandbox-proxy"}}
	for svc, raw := range services {
		for n, allowed := range reach {
			if nets(svc)[n] && !slices.Contains(allowed, svc) {
				t.Errorf("%s is on %s", svc, n)
			}
		}
		if strings.Contains(fmt.Sprint(raw.(map[string]interface{})["volumes"]), "docker.sock") && svc != "embassy-sandbox-proxy" {
			t.Errorf("%s mounts the Docker socket", svc)
		}
	}
	// Only the loader and the database itself know the owner's password.
	for svc, raw := range services {
		env := fmt.Sprint(raw.(map[string]interface{})["environment"])
		if strings.Contains(env, "WMS_DB_OWNER_PASSWORD") && svc != "wms-db" && svc != "wms-db-init" {
			t.Errorf("%s holds the WMS owner password", svc)
		}
	}
	for _, svc := range []string{"embassy-node-a", "embassy-node-b"} {
		for _, p := range services[svc].(map[string]interface{})["ports"].([]interface{}) {
			// The peer port may name a bind variable for the two-machine prod
			// profiles, but its default must still be loopback.
			port := regexp.MustCompile(`^\$\{EMBASSY_[AB]_PEER_BIND:-127\.0\.0\.1\}:`).ReplaceAllString(p.(string), "127.0.0.1:")
			if !strings.HasPrefix(port, "127.0.0.1:") {
				t.Errorf("%s publishes %q beyond localhost", svc, p)
			}
		}
	}
}

// Two-machine prod demo: each host renders only its own node (B with its
// local AI and WMS), under its own project name, with no platform stack and no
// Hardhat. Only the peer port may leave loopback; the API, MCP and blob ports
// stay on 127.0.0.1 (the API is published by that host's tunnel).
func TestEmbassyProdNodeProfiles(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	cases := map[string]struct {
		node, project string
		want          []string
	}{
		"embassy-node-a-prod": {"embassy-node-a", "agent-tale-embassy-a", []string{"embassy-node-a", "embassy-db-a", "embassy-tunnel-a", "embassy-peer-proxy-a", "retail-sim", "ollama-a"}},
		"embassy-node-b-prod": {"embassy-node-b", "agent-tale-embassy-b", []string{"embassy-node-b", "embassy-db-b", "embassy-tunnel-b", "embassy-office-b", "ollama", "wms-sim", "wms-db", "wms-db-init", "embassy-sandbox", "embassy-sandbox-proxy"}},
		"embassy-node-c-prod": {"embassy-node-c", "agent-tale-embassy-c", []string{"embassy-node-c", "embassy-db-c", "embassy-tunnel-c", "embassy-peer-proxy-c"}},
	}
	for prof, c := range cases {
		t.Run(prof, func(t *testing.T) {
			sel := selectFor(t, comps, profs, prof)
			for _, w := range c.want {
				if !sel[w] {
					t.Errorf("missing %s", w)
				}
			}
			for name, on := range sel {
				if on && !slices.Contains(c.want, name) {
					t.Errorf("%s must not be on this host", name)
				}
			}
			if profs.Profiles[prof].ProjectName != c.project {
				t.Errorf("project name %q, want %q", profs.Profiles[prof].ProjectName, c.project)
			}
			frags, err := loadFragments(composeDir, sel)
			if err != nil {
				t.Fatal(err)
			}
			services := buildServices(frags, sel)
			for _, p := range services[c.node].(map[string]interface{})["ports"].([]interface{}) {
				port := p.(string)
				if strings.HasSuffix(port, ":9443") {
					continue
				}
				if !strings.HasPrefix(port, "127.0.0.1:") {
					t.Errorf("%s publishes %q beyond localhost", c.node, port)
				}
			}
		})
	}
}

// The local two-node demo stays database- and tunnel-free: the prod-only
// components must not leak into it, and the nodes' depends_on on their
// databases must be pruned there.
func TestEmbassyTwoNodeHasNoProdComponents(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	sel := selectFor(t, comps, profs, "embassy-two-node")
	for _, c := range []string{"embassy-db-a", "embassy-db-b", "embassy-tunnel-a", "embassy-tunnel-b", "embassy-peer-proxy-a", "embassy-node-c", "embassy-db-c", "embassy-tunnel-c", "embassy-peer-proxy-c"} {
		if sel[c] {
			t.Errorf("%s must not be in the local demo", c)
		}
	}
	frags, err := loadFragments(composeDir, sel)
	if err != nil {
		t.Fatal(err)
	}
	services := buildServices(frags, sel)
	pruneDanglingDependsOn(services, sel)
	for _, svc := range []string{"embassy-node-a", "embassy-node-b"} {
		deps, _ := services[svc].(map[string]interface{})["depends_on"].(map[string]interface{})
		for d := range deps {
			if strings.HasPrefix(d, "embassy-db-") {
				t.Errorf("%s still depends on %s in the local demo", svc, d)
			}
		}
	}
}
