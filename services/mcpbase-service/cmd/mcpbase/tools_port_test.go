package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/pathfinder"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/embassyports"
)

// NFR-U4: tool-layer errors reach the operator as catalogue codes, the
// parser's line included; nothing an operator caused is a 500.
func TestToolErr_MapsToCatalogue(t *testing.T) {
	cases := map[error]string{
		fmt.Errorf("%w: x", toolgate.ErrSSRFBlocked):                       gateway.ErrCodeSSRFBlocked,
		fmt.Errorf("%w: 10.0.0.0/8", embassyports.ErrRangeNotAllowed):      gateway.ErrCodeSSRFBlocked,
		fmt.Errorf("%w: bad (line 4, column 12)", toolgate.ErrSpecInvalid): gateway.ErrCodeSpecParse,
		toolgate.ErrSpecTooLarge:                                           gateway.ErrCodePayloadTooLarge,
		toolgate.ErrConfirmConfidential:                                    gateway.ErrCodeToolConfidential,
		toolgate.ErrConfidentialAgent:                                      gateway.ErrCodeToolConfidential,
		toolgate.ErrUnknownTool:                                            gateway.ErrCodeNotFound,
		toolgate.ErrServiceExists:                                          gateway.ErrCodeConflict,
		toolgate.ErrUpstreamTimeout:                                        gateway.ErrCodeUpstreamTimeout,
		toolgate.ErrNoCredentialKey:                                        gateway.ErrCodeVaultLocked,
		toolgate.ErrBadClass:                                               gateway.ErrCodeBadRequest,
		pathfinder.ErrDockerOff:                                            gateway.ErrCodeBadRequest,
	}
	for in, want := range cases {
		var cat *gateway.CatalogError
		if got := toolErr(in); !errors.As(got, &cat) || cat.Code != want {
			t.Errorf("%v → %v, want %s", in, got, want)
		}
	}
	if toolErr(nil) != nil {
		t.Fatal("nil mapped")
	}

	// The parser's position reaches the response's detail field.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/services/import", nil)
	gateway.WriteError(rec, req, toolErr(fmt.Errorf("%w: invalid JSON (line 4, column 12)", toolgate.ErrSpecInvalid)))
	var body gateway.ErrorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != http.StatusUnprocessableEntity || body.Code != gateway.ErrCodeSpecParse || !strings.Contains(body.Detail, "line 4") {
		t.Fatalf("response = %d %+v", rec.Code, body)
	}
}
