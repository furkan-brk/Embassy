// The node's version.

package gateway

// NodeVersion is the canonical Embassy node semantic version shared between
// the node binary and GET /health. Kept in lockstep with
// services/mcpbase-service/VERSION (enforced by TestNodeVersion_MatchesFile)
// and overrideable at build time via:
//
//	-ldflags="-X github.com/agenttale/mcpbase-service/gateway.NodeVersion=X.Y.Z"
var NodeVersion = "0.1.0"
