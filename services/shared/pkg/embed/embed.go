// Package embed is the embedding-provider layer for the Lore service (agent
// memory). It mirrors shared/pkg/llm: a small interface + one file per
// provider + a factory. stdlib only, by design — the repo forbids bare
// `go mod tidy`, so no new dependency may be introduced here.
//
// A Lore pins its own provider/model/dimension on the row (models.Lore), so
// the global schema is never locked to one vector size. FromSpec builds the
// Embedder from those pinned values.
package embed

import (
	"context"
	"errors"
	"fmt"
)

// Embedder turns text into embedding vectors. Implementations must return one
// vector per input, in order, each of length Dim().
type Embedder interface {
	Embed(ctx context.Context, inputs []string) ([][]float32, error)
	Model() string
	Dim() int
}

// QueryEmbedder is implemented by embedders whose model embeds search
// queries differently from documents (asymmetric retrieval models).
type QueryEmbedder interface {
	EmbedQueries(ctx context.Context, inputs []string) ([][]float32, error)
}

// StatusError is a non-2xx answer from an HTTP embedding provider, so a
// caller can tell a rate limit or outage (worth retrying) from a permanent
// refusal such as 401/403/404/410 (not worth it).
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string { return fmt.Sprintf("embed: status %d: %s", e.Code, e.Body) }

// Transient reports whether retrying the same request could succeed.
func (e *StatusError) Transient() bool { return e.Code == 429 || e.Code >= 500 }

var (
	// ErrNoBaseURL — an openai_compat provider was requested without an endpoint.
	ErrNoBaseURL = errors.New("embed: openai_compat provider needs a base URL")
	// ErrNeedsAdapter — the "gemini" provider has no stdlib implementation here
	// (it would pull cloud.google.com/go). Register one from the cmd wiring via
	// RegisterAdapter before calling FromSpec with provider=="gemini".
	ErrNeedsAdapter = errors.New("embed: gemini provider needs an adapter registered via embed.RegisterAdapter")
	// ErrCountMismatch — provider returned a different number of vectors.
	ErrCountMismatch = errors.New("embed: provider returned wrong vector count")
	// ErrUnknownProvider — provider id not recognised.
	ErrUnknownProvider = errors.New("embed: unknown provider")
)

// AdapterFunc builds an Embedder for a model id. Registered by the cmd layer
// (lore-service / monolith) which is allowed to import aipipeline's Gemini
// client. shared must not import aipipeline (import cycle), hence this hook.
type AdapterFunc func(model string) (Embedder, error)

var geminiAdapter AdapterFunc

// RegisterAdapter installs the process-wide Gemini adapter. Call once at
// startup. Passing nil clears it.
func RegisterAdapter(fn AdapterFunc) { geminiAdapter = fn }

// FromSpec resolves an Embedder from a Lore's pinned manifest values.
//
//	provider  "gemini" | "openai_compat" | "nvidia" | "local"
//	model     provider-specific model id ("" is allowed for "local")
//	baseURL   endpoint root for openai_compat, e.g. http://localhost:11434/v1
//	apiKey    optional bearer for openai_compat (Ollama ignores it)
//
// "local" is the zero-config fallback: a hashing bag-of-words vectorizer that
// needs no network and no credentials. It gives real lexical similarity
// (dedup, near-duplicate recall) and pairs with BM25 in the retriever; it is
// not a semantic model. Use it for dev and small Lores.
func FromSpec(provider, model, baseURL, apiKey string) (Embedder, error) {
	switch provider {
	case "gemini":
		if geminiAdapter == nil {
			return nil, ErrNeedsAdapter
		}
		return geminiAdapter(model)
	case "openai_compat", "openai", "openai-compat":
		return NewOpenAICompat(baseURL, model, apiKey)
	case "nvidia":
		return NewNVIDIA(baseURL, model, apiKey)
	case "local", "hashing", "":
		return NewHashing(model), nil
	default:
		return nil, ErrUnknownProvider
	}
}
