// embassyctl is the operator CLI for the on-prem Agent Tale Embassy node
// (Plan §8 F-GW-09). It talks exclusively to the node's /admin/mcp JSON-RPC 2.0
// surface and exposes status, reports, outbox retry, audit verify/export,
// backup, and restore commands. It intentionally has no report approval command
// (ADR-K01 / K-14: Admin/Operator cannot approve reports).
package main

import (
	"context"
	"os"

	"github.com/agenttale/mcpbase-service/embassy"
)

func main() {
	cfg := embassy.ConfigFromCtlEnv()
	code := embassy.RunCLI(context.Background(), os.Args[1:], cfg, os.Stdout, os.Stderr)
	os.Exit(code)
}
