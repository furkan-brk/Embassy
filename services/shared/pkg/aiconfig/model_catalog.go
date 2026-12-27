// Which models may handle which class of data, and where they run.

package aiconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Model capability keys describe workload requirements. SlotDef continues to
// describe the existing per-service configuration surface.
const (
	CapabilityTools    = "tools"
	CapabilityRerank   = "rerank"
	CapabilityClassify = "classify"
	CapabilityPredict  = "predict"
	CapabilityImage    = "image"
	CapabilityVision   = "vision"
)

// ModelLocation says whether a model runs locally or in the cloud.
type ModelLocation string

const (
	ModelLocal ModelLocation = "local"
	ModelCloud ModelLocation = "cloud"
)

// ModelDataClass says how far the data of a request may travel.
type ModelDataClass string

const (
	ModelDataPublic  ModelDataClass = "public"
	ModelDataPrivate ModelDataClass = "private"
	ModelDataLocal   ModelDataClass = "local-only"
)

var (
	ErrModelRequest = errors.New("invalid model selection request")
	ErrNoModel      = errors.New("no eligible model")
)

// ModelRegistration is one model the operator made available, with its
// limits.
type ModelRegistration struct {
	ID                       string           `json:"id"`
	Provider                 string           `json:"provider"`
	Model                    string           `json:"model"`
	Version                  string           `json:"version"`
	Location                 ModelLocation    `json:"location"`
	Capabilities             []string         `json:"capabilities"`
	Endpoint                 string           `json:"endpoint,omitempty"`
	KeyEnv                   string           `json:"key_env,omitempty"`
	Workspace                string           `json:"workspace,omitempty"`
	Product                  string           `json:"product,omitempty"`
	Purposes                 []string         `json:"purposes,omitempty"`
	Disabled                 bool             `json:"disabled,omitempty"`
	CloudDataClasses         []ModelDataClass `json:"cloud_data_classes,omitempty"`
	ProviderMicrosPerRequest *int64           `json:"provider_micros_per_request,omitempty"`
	MonthlyRequestLimit      int64            `json:"monthly_request_limit,omitempty"`
	ProviderCurrency         string           `json:"provider_currency,omitempty"`
}

// The service builds this request from its authorized user or service scope.
// Available model registrations are supplied by the operator.
type ModelRequest struct {
	Caller     string
	Workspace  string
	Product    string
	Purpose    string
	DataClass  ModelDataClass
	Capability string
	Provider   string // Optional filter for the caller’s available adapter.
}

// ModelCatalog is the list of registered models.
type ModelCatalog struct {
	registrations []ModelRegistration
}

// NewModelCatalog preserves operator order for deterministic selection.
func NewModelCatalog(registrations []ModelRegistration) (ModelCatalog, error) {
	seen := make(map[string]bool, len(registrations))
	catalog := ModelCatalog{registrations: make([]ModelRegistration, 0, len(registrations))}
	for _, model := range registrations {
		if blank(model.ID) || blank(model.Provider) || blank(model.Model) || blank(model.Version) || len(model.Capabilities) == 0 {
			return ModelCatalog{}, errors.New("model registration needs an ID, provider, model, version and capabilities")
		}
		if (model.Location != ModelLocal && model.Location != ModelCloud) || seen[model.ID] {
			return ModelCatalog{}, fmt.Errorf("invalid or duplicate registration %q", model.ID)
		}
		for _, capability := range model.Capabilities {
			if !knownCapability(capability) {
				return ModelCatalog{}, fmt.Errorf("unknown capability for registration %q", model.ID)
			}
		}
		if len(model.CloudDataClasses) != 0 && (model.Location != ModelCloud || blank(model.Workspace) ||
			blank(model.Product) || len(model.Purposes) == 0) {
			return ModelCatalog{}, fmt.Errorf("cloud permission must name a workspace, product and purposes for %q", model.ID)
		}
		if model.MonthlyRequestLimit < 0 || (model.MonthlyRequestLimit > 0 && model.Location != ModelCloud) {
			return ModelCatalog{}, fmt.Errorf("invalid hosted request limit for %q", model.ID)
		}
		for _, class := range model.CloudDataClasses {
			if class != ModelDataPrivate && class != ModelDataPublic {
				return ModelCatalog{}, fmt.Errorf("invalid cloud data class for %q", model.ID)
			}
		}
		if model.ProviderMicrosPerRequest != nil && (model.Location != ModelCloud || *model.ProviderMicrosPerRequest < 0 ||
			len(model.ProviderCurrency) != 3 || strings.Trim(model.ProviderCurrency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "") {
			return ModelCatalog{}, fmt.Errorf("invalid provider tariff for %q", model.ID)
		}
		seen[model.ID] = true
		catalog.registrations = append(catalog.registrations, copyRegistration(model))
	}
	return catalog, nil
}

// ParseModelCatalog reads operator registrations. Unknown configuration fields
// are rejected so a misspelled scope restriction cannot become unrestricted.
func ParseModelCatalog(raw string) (ModelCatalog, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	var registrations []ModelRegistration
	if err := decoder.Decode(&registrations); err != nil {
		return ModelCatalog{}, err
	}
	if registrations == nil {
		return ModelCatalog{}, errors.New("model catalog must be an array")
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return ModelCatalog{}, errors.New("unexpected data after the model catalog")
	}
	return NewModelCatalog(registrations)
}

// SelectLocal is the explicit policy for callers approved for local processing.
// A cloud registration can be catalogued, but this selection path cannot use it.
func (c ModelCatalog) SelectLocal(request ModelRequest) (ModelRegistration, error) {
	return c.selectPlacement(request, ModelLocal)
}

// Select selects local first; a cloud registration needs an explicit grant for
// the request's exact Workspace, product, purpose and declared data class.
func (c ModelCatalog) Select(request ModelRequest) (ModelRegistration, error) {
	model, err := c.SelectLocal(request)
	if !errors.Is(err, ErrNoModel) || request.DataClass == ModelDataLocal ||
		request.Product == "embassy" || request.Product == "finter" {
		return model, err
	}
	return c.selectPlacement(request, ModelCloud)
}

func (c ModelCatalog) selectPlacement(request ModelRequest, placement ModelLocation) (ModelRegistration, error) {
	if blank(request.Caller) || blank(request.Workspace) || blank(request.Product) ||
		blank(request.Purpose) || !knownCapability(request.Capability) {
		return ModelRegistration{}, ErrModelRequest
	}
	switch request.DataClass {
	case ModelDataPublic, ModelDataPrivate, ModelDataLocal:
	default:
		return ModelRegistration{}, ErrModelRequest
	}
	for _, model := range c.registrations {
		if model.Location != placement || model.Disabled || !slices.Contains(model.Capabilities, request.Capability) {
			continue
		}
		if (request.Provider != "" && request.Provider != model.Provider) ||
			(model.Workspace != "" && model.Workspace != request.Workspace) ||
			(model.Product != "" && model.Product != request.Product) ||
			(len(model.Purposes) > 0 && !slices.Contains(model.Purposes, request.Purpose)) {
			continue
		}
		if placement == ModelCloud && !slices.Contains(model.CloudDataClasses, request.DataClass) {
			continue
		}
		return copyRegistration(model), nil
	}
	return ModelRegistration{}, ErrNoModel
}

func blank(value string) bool { return strings.TrimSpace(value) == "" }

func knownCapability(capability string) bool {
	switch capability {
	case CapabilityChat, CapabilityTools, CapabilityEmbed, CapabilityRerank, CapabilityClassify, CapabilityPredict, CapabilityImage, CapabilityVision:
		return true
	default:
		return false
	}
}

func copyRegistration(model ModelRegistration) ModelRegistration {
	model.Capabilities = slices.Clone(model.Capabilities)
	model.Purposes = slices.Clone(model.Purposes)
	model.CloudDataClasses = slices.Clone(model.CloudDataClasses)
	if model.ProviderMicrosPerRequest != nil {
		cost := *model.ProviderMicrosPerRequest
		model.ProviderMicrosPerRequest = &cost
	}
	return model
}
