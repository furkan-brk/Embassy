// Package temporalclient provides the shared Temporal dial helper used by API
// binaries to start workflows (the worker binary dials on its own). Callers
// log a dial failure and keep the in-process fallback path — Temporal being
// down must never block serving traffic.
package temporalclient

import (
	"github.com/agenttale/shared/pkg/config"
	"go.temporal.io/sdk/client"
)

// Dial connects to the Temporal frontend using the shared config.
func Dial(cfg *config.Config) (client.Client, error) {
	return client.Dial(client.Options{
		HostPort:  cfg.TemporalHostPort,
		Namespace: cfg.TemporalNamespace,
	})
}
