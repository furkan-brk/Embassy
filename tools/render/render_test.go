package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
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

// Every backend profile runs the split services behind core-service; there is
// no single-process mode anymore (v3.147 removed the monolith).
func TestBackendProfilesRunSplitServices(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, c := range comps {
		if c.ID == "monolith" {
			t.Fatal("catalog still declares a monolith component")
		}
	}
	svcs := []string{"core-service", "authsvc", "agentsvc", "aipipelinesvc", "guildsvc", "workspacesvc", "embassysvc", "assistantsvc", "loresvc"}
	for _, p := range []string{"microservices", "onprem", "vds", "dokploy", "debug", "federation"} {
		sel := selectFor(t, comps, profs, p)
		for _, s := range svcs {
			if !sel[s] {
				t.Errorf("profile %s does not select %s", p, s)
			}
		}
	}
}

func TestOptionalStorageEndpointsFollowProfile(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	endpoints := []struct {
		component string
		key       string
		address   string
		services  []string
	}{
		{"minio", "MINIO_ENDPOINT", "minio:9000", []string{"agentsvc", "aipipelineworker"}},
		{"opensearch", "OPENSEARCH_URL", "http://opensearch:9200", []string{"agentsvc", "guildsvc", "workspacesvc"}},
	}

	for _, profile := range []string{"onprem", "dokploy", "microservices", "vds", "finter"} {
		t.Run(profile, func(t *testing.T) {
			selected := selectFor(t, comps, profs, profile)
			fragments, err := loadFragments(composeDir, selected)
			if err != nil {
				t.Fatal(err)
			}
			services := buildServices(fragments, selected)
			for _, endpoint := range endpoints {
				address := ""
				if selected[endpoint.component] {
					address = endpoint.address
				}
				want := endpoint.key + "=${" + endpoint.key + ":-" + address + "}"
				for _, id := range endpoint.services {
					env := services[id].(map[string]interface{})["environment"].([]interface{})
					if !slices.Contains(env, interface{}(want)) {
						t.Errorf("%s environment is missing %s", id, want)
					}
				}
			}
		})
	}
}

func TestOnPremProductProfiles(t *testing.T) {
	comps, profiles := loadTestCatalog(t)
	for _, tc := range []struct {
		name, webRoot string
		federation    bool
	}{
		{"onprem-finter", "../../../apps/finter/build/web", false},
		{"onprem-combined", "../../../apps/web/build/web", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := selectFor(t, comps, profiles, tc.name)
			for _, id := range []string{"fintersvc", "finterworker", "frontend", "apisix", "core-service"} {
				if !selected[id] {
					t.Errorf("missing %s", id)
				}
			}
			for _, id := range []string{"minio", "opensearch", "stdiorunner", "foreignrunner"} {
				if selected[id] {
					t.Errorf("unexpected %s", id)
				}
			}
			for _, id := range []string{"embassyjobs", "chainworker"} {
				if selected[id] != tc.federation {
					t.Errorf("%s selected = %v, want %v", id, selected[id], tc.federation)
				}
			}
			fragments, err := loadFragments(composeDir, selected)
			if err != nil {
				t.Fatal(err)
			}
			services := buildServices(fragments, selected)
			for _, id := range []string{"fintersvc", "finterworker", "embassyjobs"} {
				if !selected[id] {
					continue
				}
				deps, _ := services[id].(map[string]interface{})["depends_on"].(map[string]interface{})
				migration, _ := deps["migrate"].(map[string]interface{})
				if migration["condition"] != "service_completed_successfully" {
					t.Errorf("%s must wait for platform migrations", id)
				}
			}
			if root := profiles.Profiles[tc.name].FrontendRoot; root != "" {
				if err := setFrontendRoot(services, root); err != nil {
					t.Fatal(err)
				}
			}
			volumes := services["frontend"].(map[string]interface{})["volumes"].([]interface{})
			if !slices.Contains(volumes, interface{}("${WEB_ROOT:-"+tc.webRoot+"}:/usr/share/nginx/html:ro")) {
				t.Errorf("incorrect frontend mount: %v", volumes)
			}
			coreEnv := services["core-service"].(map[string]interface{})["environment"].([]interface{})
			if !slices.Contains(coreEnv, interface{}("FINTER_SERVICE_URL=http://fintersvc:8090")) ||
				slices.Contains(coreEnv, interface{}("EMBASSY_JOBS_SERVICE_URL=http://embassyjobs:8097")) != tc.federation {
				t.Errorf("incorrect Core routing environment: %v", coreEnv)
			}
		})
	}
}

// dokploy excludes apisix even though it is always:true.
func TestDokployExcludesApisix(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	sel := selectFor(t, comps, profs, "dokploy")
	if sel["apisix"] {
		t.Error("dokploy profile must not include apisix")
	}
	ms := selectFor(t, comps, profs, "microservices")
	if !ms["apisix"] {
		t.Error("microservices profile must include apisix (always:true)")
	}
}

// The generated apisix.yaml must be well-formed for the shipped profiles.
func TestAPISIXRoutesWellFormed(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, prof := range []string{"microservices", "onprem", "vds"} {
		sel := selectFor(t, comps, profs, prof)
		frags, err := loadFragments(composeDir, sel)
		if err != nil {
			t.Fatalf("%s: load fragments: %v", prof, err)
		}
		out := filepath.Join(t.TempDir(), "apisix.yaml")
		if err := writeAPISIX(out, frags, sel); err != nil {
			t.Fatalf("%s: writeAPISIX: %v", prof, err)
		}
		b, _ := os.ReadFile(out)
		if !strings.HasSuffix(strings.TrimSpace(string(b)), "#END") {
			t.Errorf("%s: apisix.yaml missing #END terminator", prof)
		}
		var doc struct {
			Routes []map[string]interface{} `yaml:"routes"`
		}
		if err := yaml.Unmarshal(b, &doc); err != nil {
			t.Fatalf("%s: apisix.yaml parse: %v", prof, err)
		}
		var sawInternal bool
		for _, r := range doc.Routes {
			id, _ := r["id"].(string)
			_, hasURI := r["uri"]
			_, hasURIs := r["uris"]
			_, hasVars := r["vars"]
			if !hasURI && !hasURIs && !hasVars {
				t.Errorf("%s: route %q has no uri/uris/vars", prof, id)
			}
			switch id {
			case "internal-deny":
				sawInternal = true
				if _, ok := r["upstream"]; ok {
					t.Errorf("%s: internal-deny must have no upstream", prof)
				}
				pl, _ := r["plugins"].(map[string]interface{})
				fi, _ := pl["fault-injection"].(map[string]interface{})
				ab, _ := fi["abort"].(map[string]interface{})
				if code, _ := ab["http_status"].(int); code != 403 {
					t.Errorf("%s: internal-deny abort status = %v, want 403", prof, ab["http_status"])
				}
			}
		}
		if !sawInternal {
			t.Errorf("%s: apisix.yaml missing internal-deny route", prof)
		}
	}
}

// The filtered .env must not leave any fragment-referenced var unlisted.
func TestEnvFilterCoversFragmentRefs(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, prof := range []string{"microservices", "embassy-two-node"} {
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

// E9 #8: the node wallet key is held by exactly one component. compose hands the
// whole `.env` to a service through env_file, so the key must not live in the
// shared example.env, and no other fragment may name it or read the key's file.
func TestWalletKeyOnlyReachesChainworker(t *testing.T) {
	envBytes, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(envBytes), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "REGISTRY_PRIVATE_KEY") {
			t.Errorf("example.env must not define REGISTRY_PRIVATE_KEY (it lives in chain.example.env / .env.chain): %q", line)
		}
	}

	frags, err := filepath.Glob(filepath.Join(composeDir, "components", "*.yaml"))
	if err != nil || len(frags) == 0 {
		t.Fatalf("no component fragments found: %v", err)
	}
	sawChain := false
	for _, f := range frags {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(f), ".yaml")
		mentionsKey := strings.Contains(string(b), "REGISTRY_PRIVATE_KEY") || strings.Contains(string(b), "CHAIN_ENV_FILE")
		if name == "chainworker" {
			sawChain = true
			if !strings.Contains(string(b), "CHAIN_ENV_FILE") {
				t.Errorf("chainworker must read the key from its own CHAIN_ENV_FILE")
			}
			continue
		}
		if mentionsKey {
			t.Errorf("%s must not reference the wallet key or the chain env file", name)
		}
	}
	if !sawChain {
		t.Error("chainworker component fragment is missing")
	}
}

// Every profile that ships a backend pulls in the signer, so chain features
// work wherever they are configured.
func TestEveryBackendProfileHasChainworker(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, p := range []string{"microservices", "onprem", "vds", "dokploy", "debug"} {
		if sel := selectFor(t, comps, profs, p); !sel["chainworker"] {
			t.Errorf("profile %s does not select chainworker", p)
		}
	}
}

// E9 #20: the federation profile publishes the signed blob endpoint and
// nothing else of embassyjobs. The route goes straight to :8098, is GET-only,
// carries both rate limits, and has NO cors plugin (cross-site fetches are
// server-to-server; a CORS header would invite browsers). internal-deny must
// still be the first route and outrank everything.
func TestFederationBlobRoute(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	sel := selectFor(t, comps, profs, "federation")
	if !sel["embassyjobs"] || !sel["core-service"] {
		t.Fatalf("federation must select embassyjobs and core-service: %v", sortedKeys(sel))
	}
	frags, err := loadFragments(composeDir, sel)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "apisix.yaml")
	if err := writeAPISIX(out, frags, sel); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	var doc struct {
		Routes []map[string]interface{} `yaml:"routes"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Routes) == 0 || doc.Routes[0]["id"] != "internal-deny" {
		t.Fatalf("internal-deny must be the first route, got %v", doc.Routes[0]["id"])
	}
	denyPrio, _ := doc.Routes[0]["priority"].(int)
	var blob map[string]interface{}
	for _, r := range doc.Routes[1:] {
		if p, _ := r["priority"].(int); p >= denyPrio {
			t.Errorf("route %v priority %d must stay below internal-deny's %d", r["id"], p, denyPrio)
		}
		if r["id"] == "embassy-blobs" {
			blob = r
		}
	}
	if blob == nil {
		t.Fatal("federation apisix.yaml has no embassy-blobs route")
	}
	uris, _ := blob["uris"].([]interface{})
	if len(uris) != 1 || uris[0] != "/v1/blobs/*" {
		t.Errorf("embassy-blobs uris = %v", uris)
	}
	if m, _ := blob["methods"].([]interface{}); len(m) != 1 || m[0] != "GET" {
		t.Errorf("embassy-blobs must be GET-only, methods = %v", blob["methods"])
	}
	pl, _ := blob["plugins"].(map[string]interface{})
	for _, forbidden := range []string{"cors", "jwt-auth", "proxy-cache"} {
		if _, ok := pl[forbidden]; ok {
			t.Errorf("embassy-blobs must not carry the %s plugin", forbidden)
		}
	}
	for _, need := range []string{"limit-req", "limit-count"} {
		if _, ok := pl[need]; !ok {
			t.Errorf("embassy-blobs is missing the %s plugin", need)
		}
	}
	up, _ := blob["upstream"].(map[string]interface{})
	nodes, _ := up["nodes"].(map[string]interface{})
	if len(nodes) != 1 || nodes["embassyjobs:8098"] == nil {
		t.Errorf("embassy-blobs upstream must be embassyjobs:8098 only (never the :8097 jobs API), got %v", nodes)
	}

	// Every plugin the route uses is enabled in the APISIX config (a plugin
	// missing from config.yaml's list makes APISIX reject the route).
	cfgBytes, err := os.ReadFile("../../dev/deployment/config/apisix/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Plugins []string `yaml:"plugins"`
	}
	if err := yaml.Unmarshal(cfgBytes, &cfg); err != nil {
		t.Fatal(err)
	}
	enabled := map[string]bool{}
	for _, p := range cfg.Plugins {
		enabled[p] = true
	}
	for name := range pl {
		if !enabled[name] {
			t.Errorf("plugin %s is used by embassy-blobs but not enabled in apisix config.yaml", name)
		}
	}
}

// The jobs API trusts X-Wallet-Address, so embassyjobs requires core-service
// (the JWT chokepoint). No default profile includes the opt-in component.
func TestEmbassyJobsRequiresCoreService(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, p := range []string{"microservices", "onprem", "vds", "dokploy", "debug"} {
		if selectFor(t, comps, profs, p)["embassyjobs"] {
			t.Errorf("default profile %s must not include the opt-in embassyjobs", p)
		}
	}
	sel, err := resolve(comps, []string{"embassyjobs"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !sel["core-service"] {
		t.Fatal("embassyjobs must pull in core-service")
	}
}

// Finter Tail is opt-in: only the `finter` and `vds` (prod, since 2026-12-04)
// profiles select fintersvc, and then core-service learns its URL (else it answers 503 FINTER_NOT_ENABLED). The
// service is reachable through core-service only (expose, no published port),
// and the two edge routes that skip core-service must strip X-Wallet-Address,
// stay below internal-deny, and use only plugins APISIX has enabled.
func TestFinterProfile(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, p := range []string{"microservices", "onprem", "dokploy", "federation", "debug"} {
		if selectFor(t, comps, profs, p)["fintersvc"] {
			t.Errorf("profile %s must not include the opt-in fintersvc", p)
		}
	}

	envOf := func(sel map[string]bool, name string) string {
		frags, err := loadFragments(composeDir, sel)
		if err != nil {
			t.Fatal(err)
		}
		out, err := yaml.Marshal(buildServices(frags, sel)[name])
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	if core := envOf(selectFor(t, comps, profs, "microservices"), "core-service"); strings.Contains(core, "FINTER_SERVICE_URL") {
		t.Error("microservices: core-service must not get FINTER_SERVICE_URL")
	}

	vds := selectFor(t, comps, profs, "vds")
	if !vds["fintersvc"] || !vds["finterworker"] {
		t.Errorf("vds (prod) must include fintersvc and finterworker: %v", sortedKeys(vds))
	}
	if core := envOf(vds, "core-service"); !strings.Contains(core, "FINTER_SERVICE_URL=http://fintersvc:8090") {
		t.Errorf("vds: core-service must get FINTER_SERVICE_URL, got:\n%s", core)
	}

	sel := selectFor(t, comps, profs, "finter")
	if !sel["fintersvc"] || !sel["core-service"] || !sel["postgres"] || !sel["redis"] {
		t.Fatalf("finter must select fintersvc, core-service, postgres, redis: %v", sortedKeys(sel))
	}
	if core := envOf(sel, "core-service"); !strings.Contains(core, "FINTER_SERVICE_URL=http://fintersvc:8090") {
		t.Errorf("finter: core-service must get FINTER_SERVICE_URL, got:\n%s", core)
	}
	svc := envOf(sel, "fintersvc")
	if strings.Contains(svc, "ports:") || !strings.Contains(svc, "expose:") {
		t.Errorf("fintersvc must expose :8090 to the compose network only, never publish it:\n%s", svc)
	}
	if !strings.Contains(svc, "POSTGRES_DSN=") {
		t.Error("fintersvc needs POSTGRES_DSN (it starts without a database otherwise)")
	}

	frags, err := loadFragments(composeDir, sel)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "apisix.yaml")
	if err := writeAPISIX(out, frags, sel); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(out)
	var doc struct {
		Routes []map[string]interface{} `yaml:"routes"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Routes) == 0 || doc.Routes[0]["id"] != "internal-deny" {
		t.Fatalf("internal-deny must be the first route, got %v", doc.Routes[0]["id"])
	}
	denyPrio, _ := doc.Routes[0]["priority"].(int)

	cfgBytes, err := os.ReadFile("../../dev/deployment/config/apisix/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Plugins []string `yaml:"plugins"`
	}
	if err := yaml.Unmarshal(cfgBytes, &cfg); err != nil {
		t.Fatal(err)
	}
	enabled := map[string]bool{}
	for _, p := range cfg.Plugins {
		enabled[p] = true
	}

	want := map[string]struct {
		uri     string
		methods []string
	}{
		"finter-consent": {"/api/v1/finter/consent/*", []string{"GET", "POST"}},
		"finter-hugin":   {"/hugin/v1/*", []string{"POST"}},
	}
	found := 0
	for _, r := range doc.Routes[1:] {
		id, _ := r["id"].(string)
		w, ok := want[id]
		if !ok {
			continue
		}
		found++
		if p, _ := r["priority"].(int); p >= denyPrio {
			t.Errorf("%s priority %d must stay below internal-deny's %d", id, p, denyPrio)
		}
		if uris, _ := r["uris"].([]interface{}); len(uris) != 1 || uris[0] != w.uri {
			t.Errorf("%s uris = %v, want [%s]", id, r["uris"], w.uri)
		}
		var methods []string
		for _, m := range r["methods"].([]interface{}) {
			methods = append(methods, m.(string))
		}
		if strings.Join(methods, ",") != strings.Join(w.methods, ",") {
			t.Errorf("%s methods = %v, want %v", id, methods, w.methods)
		}
		pl, _ := r["plugins"].(map[string]interface{})
		for _, forbidden := range []string{"cors", "jwt-auth", "proxy-cache"} {
			if _, bad := pl[forbidden]; bad {
				t.Errorf("%s must not carry the %s plugin", id, forbidden)
			}
		}
		for _, need := range []string{"limit-req", "limit-count", "proxy-rewrite"} {
			if _, ok := pl[need]; !ok {
				t.Errorf("%s is missing the %s plugin", id, need)
			}
		}
		if rw, _ := pl["proxy-rewrite"].(map[string]interface{}); rw != nil {
			hdr, _ := rw["headers"].(map[string]interface{})
			rem, _ := hdr["remove"].([]interface{})
			if len(rem) != 1 || rem[0] != "X-Wallet-Address" {
				t.Errorf("%s must remove X-Wallet-Address (the service trusts it), got %v", id, rem)
			}
		}
		for name := range pl {
			if !enabled[name] {
				t.Errorf("plugin %s used by %s is not enabled in apisix config.yaml", name, id)
			}
		}
		up, _ := r["upstream"].(map[string]interface{})
		nodes, _ := up["nodes"].(map[string]interface{})
		if len(nodes) != 1 || nodes["fintersvc:8090"] == nil {
			t.Errorf("%s upstream must be fintersvc:8090 only, got %v", id, nodes)
		}
	}
	if found != len(want) {
		t.Errorf("found %d of %d finter routes", found, len(want))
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
	if w := nets("wms-sim"); !w["net-b"] || len(w) != 1 {
		t.Fatalf("wms-sim must sit only on node B's network: %v", w)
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

// M2 regression: APISIX host ports default to loopback (APISIX_BIND_IP:-127.0.0.1)
// to avoid Windows/WSL2 ::1 port hijacking, and APISIX waits on core-service's
// healthcheck to eliminate the startup 503 window.
func TestAPISIXLoopbackAndCoreHealthGate(t *testing.T) {
	comps, profs := loadTestCatalog(t)
	for _, prof := range []string{"microservices", "finter", "onprem", "vds", "debug", "federation"} {
		t.Run(prof, func(t *testing.T) {
			sel := selectFor(t, comps, profs, prof)
			if !sel["apisix"] || !sel["core-service"] {
				t.Fatalf("%s must select both apisix and core-service", prof)
			}
			frags, err := loadFragments(composeDir, sel)
			if err != nil {
				t.Fatal(err)
			}
			services := buildServices(frags, sel)

			apisix, _ := services["apisix"].(map[string]interface{})
			ports, _ := apisix["ports"].([]interface{})
			if len(ports) == 0 {
				t.Fatal("apisix has no published ports")
			}
			for _, p := range ports {
				s, _ := p.(string)
				if !strings.HasPrefix(s, "${APISIX_BIND_IP:-127.0.0.1}:") {
					t.Errorf("apisix port %q must default to ${APISIX_BIND_IP:-127.0.0.1}:", s)
				}
			}

			deps, _ := apisix["depends_on"].(map[string]interface{})
			coreDep, _ := deps["core-service"].(map[string]interface{})
			if coreDep["condition"] != "service_healthy" {
				t.Errorf("apisix depends_on.core-service.condition = %v, want service_healthy", coreDep["condition"])
			}

			core, _ := services["core-service"].(map[string]interface{})
			hc, _ := core["healthcheck"].(map[string]interface{})
			if hc == nil {
				t.Fatal("core-service must declare a healthcheck")
			}
			testCmd, _ := hc["test"].([]interface{})
			joined := ""
			for _, tok := range testCmd {
				joined += " " + tok.(string)
			}
			if !strings.Contains(joined, "http://localhost:8080/health") {
				t.Errorf("core-service healthcheck test = %v, want /health probe", testCmd)
			}
		})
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
		"embassy-node-b-prod": {"embassy-node-b", "agent-tale-embassy-b", []string{"embassy-node-b", "embassy-db-b", "embassy-tunnel-b", "ollama", "wms-sim"}},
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
