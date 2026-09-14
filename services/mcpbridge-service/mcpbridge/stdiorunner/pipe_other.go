//go:build !windows

package stdiorunner

import (
	"context"
	"fmt"
	"net"
)

// dialNamedPipe is unsupported off Windows; use unix:// or tcp:// instead.
func dialNamedPipe(_ context.Context, _ string) (net.Conn, error) {
	return nil, fmt.Errorf("npipe docker host is only supported on Windows; use unix:// or tcp://")
}
