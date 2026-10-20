package pathfinder

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDockerURLs_PublishedPortPreferred(t *testing.T) {
	eng := New(Config{DockerHostGateway: "localhost"}, loopbackGuard())
	c := dockerContainer{Names: []string{"/api"}}
	c.Ports = append(c.Ports, struct {
		IP          string `json:"IP"`
		PrivatePort int    `json:"PrivatePort"`
		PublicPort  int    `json:"PublicPort"`
		Type        string `json:"Type"`
	}{PrivatePort: 8080, PublicPort: 18080, Type: "tcp"})
	c.NetworkSettings.Networks = map[string]struct {
		IPAddress string `json:"IPAddress"`
	}{"bridge": {IPAddress: "172.18.0.2"}}

	urls := eng.dockerURLs(c)
	if len(urls) != 1 || urls[0] != "http://localhost:18080" {
		t.Fatalf("urls = %v, want [http://localhost:18080]", urls)
	}
}

func TestDockerURLs_FallbackToContainerIP(t *testing.T) {
	eng := New(Config{}, loopbackGuard())
	c := dockerContainer{Names: []string{"/internal"}}
	c.Ports = append(c.Ports, struct {
		IP          string `json:"IP"`
		PrivatePort int    `json:"PrivatePort"`
		PublicPort  int    `json:"PublicPort"`
		Type        string `json:"Type"`
	}{PrivatePort: 9000, Type: "tcp"})
	c.NetworkSettings.Networks = map[string]struct {
		IPAddress string `json:"IPAddress"`
	}{"bridge": {IPAddress: "172.18.0.3"}}

	urls := eng.dockerURLs(c)
	if len(urls) != 1 || urls[0] != "http://172.18.0.3:9000" {
		t.Fatalf("urls = %v, want [http://172.18.0.3:9000]", urls)
	}
}

func TestDockerURLs_BaseURLLabelOverride(t *testing.T) {
	eng := New(Config{}, loopbackGuard())
	c := dockerContainer{
		Names:  []string{"/svc"},
		Labels: map[string]string{labelBaseURL: "http://svc.internal:7000"},
	}
	urls := eng.dockerURLs(c)
	if len(urls) != 1 || urls[0] != "http://svc.internal:7000" {
		t.Fatalf("urls = %v, want the label override", urls)
	}
}

func TestScanDocker_SkipsOptOutAndProbes(t *testing.T) {
	// An OpenAPI backend one container points at via base-url label.
	api := openAPIServer(t)
	defer api.Close()

	containers := []map[string]any{
		{
			"Names":  []string{"/opted-in"},
			"Labels": map[string]string{labelBaseURL: api.URL},
		},
		{
			"Names":  []string{"/opted-out"},
			"Labels": map[string]string{labelDiscover: "false", labelBaseURL: api.URL},
		},
		{
			"Names":  []string{"/opted-out-new-label"},
			"Labels": map[string]string{labelPathfinder: "false", labelBaseURL: api.URL},
		},
	}

	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/containers/json") {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(containers)
	}))
	defer docker.Close()

	eng := New(Config{Docker: true, DockerHost: "tcp://" + strings.TrimPrefix(docker.URL, "http://")}, loopbackGuard())
	got := eng.scanDocker(context.Background())

	if len(got) != 1 {
		t.Fatalf("candidates = %d, want 1 (opt-out skipped): %+v", len(got), got)
	}
	if got[0].Kind != "openapi" {
		t.Fatalf("kind = %q, want openapi", got[0].Kind)
	}
	if got[0].Labels[labelBaseURL] != api.URL {
		t.Fatalf("labels not attached: %v", got[0].Labels)
	}
}
