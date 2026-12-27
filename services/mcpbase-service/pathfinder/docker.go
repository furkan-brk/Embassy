// Finds services in local Docker containers.

package pathfinder

// docker.go scans the Docker Engine API for running containers and derives a
// probeable base URL for each. It speaks the Engine API as plain HTTP over the
// container runtime's socket (unix), named pipe (npipe, Windows), or a TCP
// endpoint — deliberately NOT importing github.com/docker/docker, whose
// dependency tree would blow up the pinned go.mod (see CLAUDE.md). Only read-
// only GET /containers/json is used; nothing about a container is mutated.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/safego"
)

// The container list is requested on the UNVERSIONED path, so the engine answers
// with its own newest API. It used to be pinned to /v1.43, which Docker Engine 29
// rejects ("client version 1.43 is too old", minimum 1.44) — silently ending
// Docker discovery. The fields read (Id, Names, Labels, Ports) are stable across
// engine versions.

// Opt-in/out labels a customer sets on their containers.
const (
	labelPathfinder = "agenttale.pathfinder" // "false" excludes a container
	// labelDiscover is the pre-rename opt-out; still honoured so containers
	// already labelled stay excluded.
	labelDiscover = "agenttale.discover"
	labelBaseURL  = "agenttale.base-url" // explicit override for the probe URL
)

// dockerContainer is the minimal subset of GET /containers/json we read.
type dockerContainer struct {
	Names  []string          `json:"Names"`
	Image  string            `json:"Image"`
	Labels map[string]string `json:"Labels"`
	Ports  []struct {
		IP          string `json:"IP"`
		PrivatePort int    `json:"PrivatePort"`
		PublicPort  int    `json:"PublicPort"`
		Type        string `json:"Type"`
	} `json:"Ports"`
	NetworkSettings struct {
		Networks map[string]struct {
			IPAddress string `json:"IPAddress"`
		} `json:"Networks"`
	} `json:"NetworkSettings"`
}

// scanDocker lists containers and probes each derived base URL.
func (e *Engine) scanDocker(ctx context.Context) []discovery.Candidate {
	client, apiBase, err := dockerClient(e.cfg.DockerHost)
	if err != nil {
		return []discovery.Candidate{{Source: "docker", Kind: "http", Error: "docker: " + err.Error()}}
	}
	containers, err := listContainers(ctx, client, apiBase)
	if err != nil {
		return []discovery.Candidate{{Source: "docker", Kind: "http", Error: "docker: " + err.Error()}}
	}

	type target struct {
		name   string
		url    string
		labels map[string]string
	}
	var targets []target
	for _, c := range containers {
		if strings.EqualFold(c.Labels[labelPathfinder], "false") || strings.EqualFold(c.Labels[labelDiscover], "false") {
			continue
		}
		name := containerName(c)
		for _, u := range e.dockerURLs(c) {
			targets = append(targets, target{name: name, url: u, labels: c.Labels})
		}
	}

	var (
		mu   sync.Mutex
		out  []discovery.Candidate
		wg   sync.WaitGroup
		sema = make(chan struct{}, e.cfg.Concurrency)
	)
	for _, t := range targets {
		wg.Add(1)
		sema <- struct{}{}
		t := t
		safego.Go("pathfinder-docker-probe", func() {
			defer wg.Done()
			defer func() { <-sema }()
			if cand, ok := e.probe(ctx, "docker", t.name, t.url); ok {
				cand.Labels = t.labels
				mu.Lock()
				out = append(out, cand)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return out
}

// dockerURLs derives candidate base URLs for one container: an explicit
// base-url label wins; otherwise published host ports (reachable via the host
// gateway) are preferred, falling back to the container's own network IP.
func (e *Engine) dockerURLs(c dockerContainer) []string {
	if override := strings.TrimSpace(c.Labels[labelBaseURL]); override != "" {
		return []string{override}
	}
	seen := map[string]bool{}
	var urls []string
	add := func(u string) {
		if u != "" && !seen[u] {
			seen[u] = true
			urls = append(urls, u)
		}
	}

	for _, p := range c.Ports {
		if p.Type != "" && p.Type != "tcp" {
			continue
		}
		if p.PublicPort > 0 {
			add(fmt.Sprintf("http://%s:%d", e.cfg.DockerHostGateway, p.PublicPort))
		}
	}
	if len(urls) == 0 { // no published ports — reach the container directly
		for _, net := range c.NetworkSettings.Networks {
			if net.IPAddress == "" {
				continue
			}
			for _, p := range c.Ports {
				if (p.Type == "" || p.Type == "tcp") && p.PrivatePort > 0 {
					add(fmt.Sprintf("http://%s:%d", net.IPAddress, p.PrivatePort))
				}
			}
		}
	}
	return urls
}

func containerName(c dockerContainer) string {
	if len(c.Names) > 0 {
		return strings.TrimPrefix(c.Names[0], "/")
	}
	return c.Image
}

// listContainers calls GET /containers/json and decodes the running set.
func listContainers(ctx context.Context, client *http.Client, apiBase string) ([]dockerContainer, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+"/containers/json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return nil, fmt.Errorf("containers/json: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var containers []dockerContainer
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&containers); err != nil {
		return nil, fmt.Errorf("decode containers: %w", err)
	}
	return containers, nil
}

// dockerClient builds an HTTP client and API base for the given host. Supported
// forms: "unix:///path", "npipe:////./pipe/name", "tcp://host:port". An empty
// host defaults to the platform's conventional endpoint.
func dockerClient(host string) (*http.Client, string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		host = defaultDockerHost()
	}

	switch {
	case strings.HasPrefix(host, "tcp://"):
		return &http.Client{Timeout: 10 * time.Second}, "http://" + strings.TrimPrefix(host, "tcp://"), nil

	case strings.HasPrefix(host, "unix://"):
		socket := strings.TrimPrefix(host, "unix://")
		tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
		}}
		return &http.Client{Transport: tr, Timeout: 10 * time.Second}, "http://docker", nil

	case strings.HasPrefix(host, "npipe://"):
		pipe := npipePath(strings.TrimPrefix(host, "npipe://"))
		tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialNamedPipe(ctx, pipe)
		}}
		return &http.Client{Transport: tr, Timeout: 10 * time.Second}, "http://docker", nil

	default:
		return nil, "", fmt.Errorf("unsupported docker host %q (want unix://, npipe:// or tcp://)", host)
	}
}

func defaultDockerHost() string {
	if runtime.GOOS == "windows" {
		return `npipe:////./pipe/docker_engine`
	}
	return "unix:///var/run/docker.sock"
}

// npipePath normalises "//./pipe/docker_engine" (from an npipe:// URL) into the
// Windows device path "\\.\pipe\docker_engine".
func npipePath(p string) string {
	return `\\` + strings.ReplaceAll(strings.TrimLeft(p, "/"), "/", `\`)
}
