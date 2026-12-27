// Builds the outgoing HTTP request for a tool that came from an OpenAPI
// operation.

package openapi

import (
	"context"
	"net/http"

	sharedopenapi "github.com/agenttale/shared/pkg/openapi"
)

// AuthApplier attaches a credential to an outgoing request. nil means "no
// auth". It is the shared type, re-exported so existing callers keep compiling.
type AuthApplier = sharedopenapi.AuthApplier

// BuildRequest assembles the upstream HTTP request for one parsed operation.
// The argument-location convention and the required-argument check live in
// shared/pkg/openapi.BuildRequest, which the on-prem node (mcpbase-service
// cmd/mcpbase), the platform executor (embassy-service) and the in-app
// assistant all call so the three cannot drift. Callers own the transport and
// must send the result through their own guard (netguard on the platform, the
// operator-configured upstream on the on-prem node).
func BuildRequest(ctx context.Context, baseURL string, t *Tool, args map[string]any, auth AuthApplier) (*http.Request, error) {
	if t == nil {
		return sharedopenapi.BuildRequest(ctx, baseURL, nil, args, auth)
	}
	return sharedopenapi.BuildRequest(ctx, baseURL, &sharedopenapi.RequestSpec{
		Name:         t.Name,
		Method:       t.HTTPMethod,
		PathTemplate: t.PathTemplate,
		InputSchema:  t.InputSchema,
	}, args, auth)
}

// ToolFromStored rebuilds the request-relevant part of a Tool from its
// persisted form (models.ToolDef keeps the schema as a JSON string).
func ToolFromStored(name, method, pathTemplate, inputSchema string) (*Tool, error) {
	s, err := sharedopenapi.SpecFromStored(name, method, pathTemplate, []byte(inputSchema))
	if err != nil {
		return nil, err
	}
	return &Tool{Name: name, HTTPMethod: method, PathTemplate: pathTemplate, InputSchema: s.InputSchema}, nil
}
