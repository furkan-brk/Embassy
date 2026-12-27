// Embedder for any OpenAI-compatible endpoint.

package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	oaTimeout   = 120 * time.Second // a local model on CPU can be slow
	oaMaxBody   = 16 << 20          // 16 MiB — embeddings for a big batch
	oaErrSnip   = 500
	oaBatchSize = 64 // inputs per request
)

// openAICompatEmbedder calls any OpenAI-compatible POST {base}/embeddings
// endpoint (Ollama, LM Studio, vLLM, OpenAI itself). stdlib only.
type openAICompatEmbedder struct {
	url    string
	model  string
	apiKey string
	http   *http.Client
	dim    int // learned from the first response

	// Optional request extras (zero = not sent). NVIDIA's hosted embedding
	// API needs inputType on its asymmetric retrieval models and honours
	// dimensions on its Matryoshka models; see NewNVIDIA.
	inputType  string
	dimensions int
	truncate   string
	batchSize  int // 0 = oaBatchSize
}

// NewOpenAICompat builds an embedder for baseURL. "/embeddings" is appended
// (baseURL should already end in "/v1" for OpenAI/Ollama). apiKey is sent only
// when non-empty.
func NewOpenAICompat(baseURL, model, apiKey string) (Embedder, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, ErrNoBaseURL
	}
	return &openAICompatEmbedder{
		url:    baseURL + "/embeddings",
		model:  strings.TrimSpace(model),
		apiKey: strings.TrimSpace(apiKey),
		http:   &http.Client{Timeout: oaTimeout},
	}, nil
}

// NVIDIA defaults for build.nvidia.com. llama-3.2-nv-embedqa-1b-v2 is a
// Matryoshka model, so it can answer at exactly the 768 dimensions the
// OpenSearch index is fixed to (shared/pkg/search/mapping.go).
const (
	NVIDIABaseURL    = "https://integrate.api.nvidia.com/v1"
	NVIDIAModel      = "nvidia/llama-3.2-nv-embedqa-1b-v2"
	NVIDIADimensions = 768
	nvidiaBatchSize  = 32
)

// NewNVIDIA builds an embedder for NVIDIA's hosted OpenAI-compatible
// endpoint. Empty baseURL/model take the defaults above. The retrieval
// models reject a request without input_type: Embed sends "passage" and
// EmbedQueries (QueryEmbedder) sends "query". Long texts are truncated
// server-side instead of failing the whole batch.
func NewNVIDIA(baseURL, model, apiKey string) (Embedder, error) {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = NVIDIABaseURL
	}
	if strings.TrimSpace(model) == "" {
		model = NVIDIAModel
	}
	e, err := NewOpenAICompat(baseURL, model, apiKey)
	if err != nil {
		return nil, err
	}
	oa := e.(*openAICompatEmbedder)
	oa.inputType = "passage"
	oa.dimensions = NVIDIADimensions
	oa.truncate = "END"
	oa.batchSize = nvidiaBatchSize
	return oa, nil
}

func (e *openAICompatEmbedder) Model() string { return e.model }
func (e *openAICompatEmbedder) Dim() int      { return e.dim }

func (e *openAICompatEmbedder) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	return e.embed(ctx, inputs, e.inputType)
}

// EmbedQueries embeds search queries. Only models that take an input_type
// (NewNVIDIA) send "query"; for the rest it is the same as Embed.
func (e *openAICompatEmbedder) EmbedQueries(ctx context.Context, inputs []string) ([][]float32, error) {
	if e.inputType == "" {
		return e.Embed(ctx, inputs)
	}
	return e.embed(ctx, inputs, "query")
}

func (e *openAICompatEmbedder) embed(ctx context.Context, inputs []string, inputType string) ([][]float32, error) {
	size := e.batchSize
	if size <= 0 {
		size = oaBatchSize
	}
	out := make([][]float32, 0, len(inputs))
	for start := 0; start < len(inputs); start += size {
		end := min(start+size, len(inputs))
		batch, err := e.embedBatch(ctx, inputs[start:end], inputType)
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
	}
	if len(out) != len(inputs) {
		return nil, fmt.Errorf("%w: got %d for %d inputs", ErrCountMismatch, len(out), len(inputs))
	}
	return out, nil
}

type oaEmbedReq struct {
	Model      string   `json:"model"`
	Input      []string `json:"input"`
	InputType  string   `json:"input_type,omitempty"`
	Dimensions int      `json:"dimensions,omitempty"`
	Truncate   string   `json:"truncate,omitempty"`
}

type oaEmbedResp struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (e *openAICompatEmbedder) embedBatch(ctx context.Context, inputs []string, inputType string) ([][]float32, error) {
	body, err := json.Marshal(oaEmbedReq{
		Model: e.model, Input: inputs,
		InputType: inputType, Dimensions: e.dimensions, Truncate: e.truncate,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	resp, err := e.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embed: request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, oaMaxBody))
	if err != nil {
		return nil, fmt.Errorf("embed: read: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &StatusError{Code: resp.StatusCode, Body: fmt.Sprintf("%.*s", oaErrSnip, raw)}
	}

	var parsed oaEmbedResp
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("embed: decode: %w", err)
	}
	if len(parsed.Data) != len(inputs) {
		return nil, fmt.Errorf("%w: got %d for %d inputs", ErrCountMismatch, len(parsed.Data), len(inputs))
	}
	vecs := make([][]float32, len(parsed.Data))
	for i, d := range parsed.Data {
		vecs[i] = d.Embedding
		if e.dim == 0 && len(d.Embedding) > 0 {
			e.dim = len(d.Embedding)
		}
	}
	return vecs, nil
}
