//go:build windows

package pathfinder

import (
	"context"
	"net"
	"time"

	winio "github.com/Microsoft/go-winio"
)

// dialNamedPipe connects to a Windows named pipe (Docker Desktop's
// \\.\pipe\docker_engine). go-winio is already in the pinned dependency tree
// (an indirect of go-ethereum), so this adds no new module.
func dialNamedPipe(ctx context.Context, path string) (net.Conn, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}
	return winio.DialPipeContext(ctx, path)
}
