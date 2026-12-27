// Opens the local model of the platform or of a node.

package aiconfig

import (
	"os"

	"github.com/agenttale/shared/pkg/llm"
)

// OpenLocalModel selects and opens a guarded local completion transport. The
// legacy configuration is consulted only when the operator has no catalog.
func OpenLocalModel(request ModelRequest) (ModelRegistration, *llm.LocalText, bool, error) {
	return openLocalModel(request, llm.LocalTextFromEnv, llm.NewLocalText)
}

// OpenNodeLocalModel also supports Embassy's guarded Docker-local transport.
func OpenNodeLocalModel(request ModelRequest) (ModelRegistration, *llm.LocalText, bool, error) {
	return openLocalModel(request, llm.NodeLocalTextFromEnv, llm.NewNodeLocalText)
}

func openLocalModel(request ModelRequest, legacy func() (*llm.LocalText, error), open func(string, string, string) (*llm.LocalText, error)) (ModelRegistration, *llm.LocalText, bool, error) {
	request.Provider = "openai_compat"
	raw := os.Getenv("MANAGED_MODEL_CATALOG_JSON")
	if raw == "" {
		local, err := legacy()
		if err != nil {
			return ModelRegistration{}, nil, false, err
		}
		catalog, err := NewModelCatalog([]ModelRegistration{{
			ID: "legacy-local", Provider: request.Provider, Model: local.Model(), Version: local.Model(),
			Location: ModelLocal, Capabilities: []string{CapabilityChat, CapabilityTools},
		}})
		if err != nil {
			return ModelRegistration{}, nil, false, err
		}
		model, err := catalog.SelectLocal(request)
		return model, local, false, err
	}
	catalog, err := ParseModelCatalog(raw)
	if err != nil {
		return ModelRegistration{}, nil, true, err
	}
	model, err := catalog.SelectLocal(request)
	if err != nil {
		return ModelRegistration{}, nil, true, err
	}
	var apiKey string
	if model.KeyEnv != "" {
		apiKey = os.Getenv(model.KeyEnv)
		if apiKey == "" {
			return ModelRegistration{}, nil, true, ErrNoModel
		}
	}
	local, err := open(model.Endpoint, model.Model, apiKey)
	return model, local, true, err
}
