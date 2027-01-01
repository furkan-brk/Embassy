// What the dashboard needs to connect an app: where the node answers on its
// own computer, and the bridge program with the node's certificate.
package gateway

import (
	"bytes"
	"encoding/pem"
	"net/http"
	"os"
)

// ExternalSetup comes from the node's environment. Node is the address the
// bridge uses on the node's own computer; empty means that no app on the
// user's computer can reach this node, so the dashboard offers no steps.
type ExternalSetup struct {
	Node   string
	Bridge string // Windows build of cmd/embassy-mcp
	CA     string // PEM file with the certificate that signed the node's TLS
}

// SetupCAMark separates the program from the certificate appended to it.
// cmd/embassy-mcp looks for the same text.
const SetupCAMark = "\n--embassy-node-ca--\n"

func (s ExternalSetup) canDownload() bool {
	info, err := os.Stat(s.Bridge)
	return s.Node != "" && err == nil && !info.IsDir()
}

// installer returns the bridge with the node's certificate at its end. Only
// CERTIFICATE blocks are copied, so a mixed file cannot leak a private key.
func (s ExternalSetup) installer() ([]byte, bool) {
	if !s.canDownload() {
		return nil, false
	}
	program, err := os.ReadFile(s.Bridge)
	if err != nil {
		return nil, false
	}
	rest, err := os.ReadFile(s.CA)
	if err != nil {
		return nil, false
	}
	var certs bytes.Buffer
	for block, next := pem.Decode(rest); block != nil; block, next = pem.Decode(next) {
		if block.Type == "CERTIFICATE" {
			_ = pem.Encode(&certs, &pem.Block{Type: block.Type, Bytes: block.Bytes})
		}
	}
	if certs.Len() == 0 {
		return nil, false
	}
	return append(append(program, SetupCAMark...), certs.Bytes()...), true
}

// externalMCP answers the dashboard's External MCP page. A node with the
// feature off says so, instead of looking like an unknown address.
func (dr *DashboardRouter) externalMCP(w http.ResponseWriter, r *http.Request, actor string) {
	if dr.external == nil {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "node": dr.externalSetup.Node})
		return
	}
	dr.external.panel(w, r, actor)
}
