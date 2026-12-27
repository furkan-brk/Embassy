// Looks for an OpenAPI document at the usual paths of a base URL.

package embassy

import (
	"fmt"
	"strings"

	"github.com/agenttale/embassy-service/embassy/openapi"
)

// wellKnownSpecPaths are probed in order when an import request carries only a
// base URL. First parseable document wins.
var wellKnownSpecPaths = []string{
	"/openapi.json",
	"/swagger.json",
	"/v3/api-docs",
	"/openapi.yaml",
	"/openapi.yml",
	"/swagger.yaml",
	"/api-docs",
	"/api/openapi.json",
	"/.well-known/openapi.json",
}

// DiscoverSpec probes the base URL's well-known spec locations and returns the
// first document that parses as OpenAPI/Swagger, along with the URL it was
// found at. Every fetch goes through the SSRF guard (the base URL was already
// validated by the caller; redirect targets are not followed cross-host by
// the default client policy and the final URL re-check in fetchSpec).
func (s *Service) DiscoverSpec(baseURL string) ([]byte, string, error) {
	base := strings.TrimRight(baseURL, "/")
	var lastErr error
	for _, p := range wellKnownSpecPaths {
		specURL := base + p
		body, err := s.fetchSpec(specURL)
		if err != nil {
			lastErr = err
			continue
		}
		if _, err := openapi.Parse(body); err != nil {
			lastErr = err
			continue
		}
		return body, specURL, nil
	}
	if lastErr != nil {
		return nil, "", fmt.Errorf("no OpenAPI spec found under %s (last error: %v)", base, lastErr)
	}
	return nil, "", fmt.Errorf("no OpenAPI spec found under %s", base)
}
