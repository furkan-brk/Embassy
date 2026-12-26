// Command render turns a deployment profile into a deployable topology: a
// docker-compose services block, a filtered .env, a declarative APISIX route
// file and an images.list — driven by dev/deployment/catalog/{components,profiles}.yaml
// and the per-component compose fragments under dev/deployment/targets/compose/.
//
// Agent Tale has no license/feature concept, so profiles list components
// directly (unlike referans sistemin feature-catalog). See
// docs/mimari/rfc/platform-parity.md §B.2 and rfc/apisix-edge.md.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type component struct {
	ID                 string   `yaml:"id"`
	Always             bool     `yaml:"always"`
	Requires           []string `yaml:"requires"`
	OptionalDownstream []string `yaml:"optional_downstream"`
	ConflictsWith      []string `yaml:"conflicts_with"`
}

type componentsFile struct {
	Components []component `yaml:"components"`
}

type profile struct {
	Extends    string   `yaml:"extends"`
	Components []string `yaml:"components"`
	Exclude    []string `yaml:"exclude"`
	// ProjectName overrides base.yaml's compose `name:` for a stack that must
	// not share the main agent-tale project (and its volumes), e.g. the
	// two-node Embassy demo.
	ProjectName  string `yaml:"project_name"`
	FrontendRoot string `yaml:"frontend_root"`
}

type profilesFile struct {
	Profiles map[string]profile `yaml:"profiles"`
}

type conditionalEnvEntry struct {
	Key               string `yaml:"key"`
	RequiresComponent string `yaml:"requires_component"`
	Value             string `yaml:"value"`
}

type fragment struct {
	Service        map[string]interface{}   `yaml:"service"`
	GatewayRoutes  []map[string]interface{} `yaml:"gateway_routes"`
	ConditionalEnv []conditionalEnvEntry    `yaml:"conditional_env"`
	raw            string
}

func main() {
	profileFlag := flag.String("profile", "", "named profile from profiles.yaml (required)")
	catalogDir := flag.String("catalog-dir", "dev/deployment/catalog", "directory with components.yaml + profiles.yaml")
	composeDir := flag.String("compose-dir", "dev/deployment/targets/compose", "directory with base.yaml + components/*.yaml")
	envDefaults := flag.String("env-defaults", "dev/deployment/env/example.env", "source of variable name -> default value/comment lookup")
	imagesMode := flag.String("images", "build", "build (keep service.build) | registry (drop build, use service.image)")
	outDir := flag.String("out", "dev/deployment/out", "output directory")
	flag.Parse()

	if *profileFlag == "" {
		log.Fatal("--profile is required")
	}
	if *imagesMode != "build" && *imagesMode != "registry" {
		log.Fatalf("--images must be build or registry, got %q", *imagesMode)
	}

	comps, err := loadComponents(filepath.Join(*catalogDir, "components.yaml"))
	if err != nil {
		log.Fatalf("load components.yaml: %v", err)
	}
	profs, err := loadProfiles(filepath.Join(*catalogDir, "profiles.yaml"))
	if err != nil {
		log.Fatalf("load profiles.yaml: %v", err)
	}

	wanted, excluded, err := profileComponents(profs, *profileFlag)
	if err != nil {
		log.Fatalf("profile: %v", err)
	}

	selected, err := resolve(comps, wanted, excluded)
	if err != nil {
		log.Fatalf("resolve: %v", err)
	}
	if err := validate(comps, selected); err != nil {
		log.Fatalf("validate: %v", err)
	}

	frags, err := loadFragments(*composeDir, selected)
	if err != nil {
		log.Fatalf("load fragments: %v", err)
	}
	base, err := loadYAMLMap(filepath.Join(*composeDir, "base.yaml"))
	if err != nil {
		log.Fatalf("load base.yaml: %v", err)
	}

	if pn := profs.Profiles[*profileFlag].ProjectName; pn != "" {
		base["name"] = pn
	}

	services := buildServices(frags, selected)
	if root := profs.Profiles[*profileFlag].FrontendRoot; root != "" {
		if err := setFrontendRoot(services, root); err != nil {
			log.Fatalf("profile %q: %v", *profileFlag, err)
		}
	}
	applyImagesMode(services, *imagesMode)
	pruneDanglingDependsOn(services, selected)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatalf("mkdir out: %v", err)
	}
	if err := writeCompose(filepath.Join(*outDir, "compose.generated.yaml"), services, base); err != nil {
		log.Fatalf("write compose: %v", err)
	}
	if err := writeAPISIX(filepath.Join(*outDir, "apisix.yaml"), frags, selected); err != nil {
		log.Fatalf("write apisix.yaml: %v", err)
	}
	if err := writeEnv(filepath.Join(*outDir, ".env"), *envDefaults, frags, base); err != nil {
		log.Fatalf("write .env: %v", err)
	}
	if err := writeImagesList(filepath.Join(*outDir, "images.list"), *envDefaults, services, selected); err != nil {
		log.Fatalf("write images.list: %v", err)
	}

	names := sortedKeys(selected)
	fmt.Printf("rendered profile %q: %d components -> %s\n", *profileFlag, len(names), *outDir)
	for _, n := range names {
		fmt.Printf("  - %s\n", n)
	}
}

func loadComponents(path string) (map[string]component, error) {
	var f componentsFile
	if err := loadYAML(path, &f); err != nil {
		return nil, err
	}
	out := make(map[string]component, len(f.Components))
	for _, c := range f.Components {
		out[c.ID] = c
	}
	return out, nil
}

func loadProfiles(path string) (*profilesFile, error) {
	var f profilesFile
	if err := loadYAML(path, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func loadYAML(path string, v interface{}) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(b, v)
}

func loadYAMLMap(path string) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := loadYAML(path, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// profileComponents resolves `extends` (one level) and returns the wanted and
// excluded id sets for a named profile.
func profileComponents(pf *profilesFile, name string) (wanted []string, excluded map[string]bool, err error) {
	p, ok := pf.Profiles[name]
	if !ok {
		return nil, nil, fmt.Errorf("unknown profile %q (not in profiles.yaml)", name)
	}
	excluded = map[string]bool{}
	seen := map[string]bool{}
	add := func(ids []string) {
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				wanted = append(wanted, id)
			}
		}
	}
	if p.Extends != "" {
		parent, ok := pf.Profiles[p.Extends]
		if !ok {
			return nil, nil, fmt.Errorf("profile %q extends unknown profile %q", name, p.Extends)
		}
		if parent.Extends != "" {
			return nil, nil, fmt.Errorf("profile %q: nested extends (%q -> %q) not supported", name, p.Extends, parent.Extends)
		}
		add(parent.Components)
		for _, id := range parent.Exclude {
			excluded[id] = true
		}
	}
	add(p.Components)
	for _, id := range p.Exclude {
		excluded[id] = true
	}
	sort.Strings(wanted)
	return wanted, excluded, nil
}

// resolve expands the wanted list into the full component set: always-on
// components + wanted + transitive `requires` closure, minus `excluded`.
func resolve(comps map[string]component, wanted []string, excluded map[string]bool) (map[string]bool, error) {
	selected := map[string]bool{}
	for id, c := range comps {
		if c.Always {
			selected[id] = true
		}
	}
	for _, id := range wanted {
		selected[id] = true
	}

	queue := sortedKeys(selected)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		c, ok := comps[id]
		if !ok {
			return nil, fmt.Errorf("component %q selected but not in components.yaml", id)
		}
		for _, req := range c.Requires {
			if !selected[req] {
				selected[req] = true
				queue = append(queue, req)
			}
		}
	}

	for id := range excluded {
		if _, ok := comps[id]; !ok {
			return nil, fmt.Errorf("profile excludes unknown component %q", id)
		}
		delete(selected, id)
	}
	// An exclude that drops a still-required component is a profile error.
	for id := range selected {
		for _, req := range comps[id].Requires {
			if excluded[req] {
				return nil, fmt.Errorf("component %q requires %q but the profile excludes it", id, req)
			}
		}
	}
	return selected, nil
}

func validate(comps map[string]component, selected map[string]bool) error {
	for id := range selected {
		if _, ok := comps[id]; !ok {
			return fmt.Errorf("selected component %q has no catalog entry", id)
		}
	}
	for id := range selected {
		for _, other := range comps[id].ConflictsWith {
			if selected[other] {
				return fmt.Errorf("conflicting components selected: %q and %q cannot be deployed together", id, other)
			}
		}
	}
	return nil
}

func loadFragments(composeDir string, selected map[string]bool) (map[string]*fragment, error) {
	out := make(map[string]*fragment, len(selected))
	for id := range selected {
		path := filepath.Join(composeDir, "components", id+".yaml")
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("component %q: %w", id, err)
		}
		var f fragment
		if err := yaml.Unmarshal(b, &f); err != nil {
			return nil, fmt.Errorf("component %q: parse: %w", id, err)
		}
		f.raw = string(b)
		out[id] = &f
	}
	return out, nil
}

func buildServices(frags map[string]*fragment, selected map[string]bool) map[string]interface{} {
	services := make(map[string]interface{}, len(frags))
	for id, f := range frags {
		if f.Service != nil {
			services[id] = f.Service
		}
	}
	for id, f := range frags {
		if len(f.ConditionalEnv) == 0 {
			continue
		}
		svc, ok := services[id].(map[string]interface{})
		if !ok {
			continue
		}
		env, ok := svc["environment"].([]interface{})
		if !ok {
			continue
		}
		for _, ce := range f.ConditionalEnv {
			if !selected[ce.RequiresComponent] {
				continue
			}
			replaced := false
			for i, line := range env {
				s, ok := line.(string)
				if !ok {
					continue
				}
				if strings.HasPrefix(s, ce.Key+"=") {
					env[i] = ce.Key + "=" + ce.Value
					replaced = true
					break
				}
			}
			if !replaced {
				env = append(env, ce.Key+"="+ce.Value)
			}
		}
		svc["environment"] = env
	}
	return services
}

// setFrontendRoot keeps the nginx and edge configuration shared by all appliances.
func setFrontendRoot(services map[string]interface{}, root string) error {
	frontend, ok := services["frontend"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("frontend_root requires the frontend component")
	}
	volumes, _ := frontend["volumes"].([]interface{})
	const webMount = ":/usr/share/nginx/html:ro"
	for i, volume := range volumes {
		mount, ok := volume.(string)
		if ok && strings.HasSuffix(mount, webMount) {
			volumes[i] = "${WEB_ROOT:-" + root + "}" + webMount
			return nil
		}
	}
	return fmt.Errorf("frontend HTML mount is missing")
}

// applyImagesMode: in "registry" mode drop `build` and keep `image`; in
// "build" mode drop the `image: ${SVC_IMG}` hint (dev builds from source).
func applyImagesMode(services map[string]interface{}, mode string) {
	for _, svcRaw := range services {
		svc, ok := svcRaw.(map[string]interface{})
		if !ok {
			continue
		}
		switch mode {
		case "registry":
			if _, hasImg := svc["image"]; hasImg {
				delete(svc, "build")
			}
		case "build":
			if _, hasBuild := svc["build"]; hasBuild {
				delete(svc, "image")
			}
		}
	}
}

// pruneDanglingDependsOn removes depends_on entries whose target isn't in the
// final selection — this is what makes optional downstreams actually optional
// in a partial render.
func pruneDanglingDependsOn(services map[string]interface{}, selected map[string]bool) {
	for _, svcRaw := range services {
		svc, ok := svcRaw.(map[string]interface{})
		if !ok {
			continue
		}
		dep, ok := svc["depends_on"]
		if !ok {
			continue
		}
		switch d := dep.(type) {
		case map[string]interface{}:
			for target := range d {
				if !selected[target] {
					delete(d, target)
				}
			}
			if len(d) == 0 {
				delete(svc, "depends_on")
			}
		case []interface{}:
			kept := make([]interface{}, 0, len(d))
			for _, t := range d {
				if name, ok := t.(string); ok && !selected[name] {
					continue
				}
				kept = append(kept, t)
			}
			if len(kept) == 0 {
				delete(svc, "depends_on")
			} else {
				svc["depends_on"] = kept
			}
		}
	}
}

func writeCompose(path string, services map[string]interface{}, base map[string]interface{}) error {
	out := map[string]interface{}{"services": services}
	for _, key := range []string{"name", "volumes", "secrets", "networks"} {
		if v, ok := base[key]; ok {
			out[key] = v
		}
	}
	b, err := yaml.Marshal(out)
	if err != nil {
		return err
	}
	header := "# Generated by tools/render. Do NOT edit by hand — edit dev/deployment/catalog/\n" +
		"# and dev/deployment/targets/compose/ instead, then re-render.\n"
	return os.WriteFile(path, []byte(header+string(b)), 0o644)
}

func writeAPISIX(path string, frags map[string]*fragment, selected map[string]bool) error {
	var routes []map[string]interface{}
	for _, id := range sortedKeys(selected) {
		routes = append(routes, frags[id].GatewayRoutes...)
	}
	header := "# Generated by tools/render — standalone APISIX route file (config_provider: yaml).\n" +
		"# Do NOT edit by hand. See dev/deployment/targets/compose/components/*.yaml (gateway_routes).\n"
	if len(routes) == 0 {
		return os.WriteFile(path, []byte(header+"routes: []\n#END\n"), 0o644)
	}
	b, err := yaml.Marshal(map[string]interface{}{"routes": routes})
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(header+string(b)+"#END\n"), 0o644)
}

var varRefPattern = regexp.MustCompile(`\$\{([A-Z0-9_]+)(?::-[^}]*)?\}`)
var varLinePattern = regexp.MustCompile(`^([A-Z0-9_]+)=(.*)$`)

func loadEnvDefaults(path string) (map[string]string, error) {
	src, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	out := map[string]string{}
	scanner := bufio.NewScanner(src)
	for scanner.Scan() {
		m := varLinePattern.FindStringSubmatch(scanner.Text())
		if m == nil {
			continue
		}
		if _, exists := out[m[1]]; !exists {
			out[m[1]] = m[2]
		}
	}
	return out, scanner.Err()
}

func writeEnv(path, envDefaults string, frags map[string]*fragment, base map[string]interface{}) error {
	needed := map[string]bool{}
	for _, f := range frags {
		for _, m := range varRefPattern.FindAllStringSubmatch(f.raw, -1) {
			needed[m[1]] = true
		}
	}
	if baseYAML, err := yaml.Marshal(base); err == nil {
		for _, m := range varRefPattern.FindAllStringSubmatch(string(baseYAML), -1) {
			needed[m[1]] = true
		}
	}

	src, err := os.Open(envDefaults)
	if err != nil {
		return err
	}
	defer src.Close()

	var out strings.Builder
	out.WriteString("# Generated by tools/render from ")
	out.WriteString(envDefaults)
	out.WriteString(".\n")
	out.WriteString("# Only the variables referenced by the selected component set.\n\n")

	scanner := bufio.NewScanner(src)
	seen := map[string]bool{}
	for scanner.Scan() {
		line := scanner.Text()
		m := varLinePattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if needed[m[1]] && !seen[m[1]] {
			out.WriteString(line)
			out.WriteString("\n")
			seen[m[1]] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	var missing []string
	for v := range needed {
		if !seen[v] {
			missing = append(missing, v)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		out.WriteString("\n# Referenced by selected components but missing from ")
		out.WriteString(envDefaults)
		out.WriteString(":\n")
		for _, v := range missing {
			out.WriteString("# ")
			out.WriteString(v)
			out.WriteString("=\n")
		}
	}
	return os.WriteFile(path, []byte(out.String()), 0o644)
}

func writeImagesList(path, envDefaults string, services map[string]interface{}, selected map[string]bool) error {
	defaults, err := loadEnvDefaults(envDefaults)
	if err != nil {
		return err
	}

	var out strings.Builder
	out.WriteString("# Generated by tools/render from ")
	out.WriteString(envDefaults)
	out.WriteString(".\n")
	out.WriteString("# Concrete image references for the selected component set.\n\n")

	seen := map[string]bool{}
	var images []string
	for _, id := range sortedKeys(selected) {
		svc, ok := services[id].(map[string]interface{})
		if !ok {
			continue
		}
		imgRaw, ok := svc["image"].(string)
		if !ok || imgRaw == "" {
			continue
		}
		m := varRefPattern.FindStringSubmatch(imgRaw)
		if m == nil {
			if !seen[imgRaw] {
				seen[imgRaw] = true
				images = append(images, imgRaw)
			}
			continue
		}
		value, known := defaults[m[1]]
		if !known || value == "" {
			out.WriteString("# ")
			out.WriteString(m[1])
			out.WriteString(" referenced by ")
			out.WriteString(id)
			out.WriteString(" but missing from ")
			out.WriteString(envDefaults)
			out.WriteString("\n")
			continue
		}
		if !seen[value] {
			seen[value] = true
			images = append(images, value)
		}
	}
	sort.Strings(images)
	for _, img := range images {
		out.WriteString(img)
		out.WriteString("\n")
	}
	return os.WriteFile(path, []byte(out.String()), 0o644)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
