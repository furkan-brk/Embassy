package embed

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func cosine(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func TestHashingEmbedderLexicalSimilarity(t *testing.T) {
	e := NewHashing("")
	if e.Dim() != hashingDefaultDim {
		t.Fatalf("dim = %d, want %d", e.Dim(), hashingDefaultDim)
	}
	vs, err := e.Embed(context.Background(), []string{
		"the quick brown fox jumps over the lazy dog",
		"a quick brown fox leaps over a lazy dog",
		"completely unrelated sentence about databases and indexes",
	})
	if err != nil {
		t.Fatal(err)
	}
	near := cosine(vs[0], vs[1])
	far := cosine(vs[0], vs[2])
	if near <= far {
		t.Fatalf("expected near(%.3f) > far(%.3f)", near, far)
	}
	if near < 0.3 {
		t.Fatalf("near-duplicate cosine too low: %.3f", near)
	}
}

func TestHashingEmbedderDimOverride(t *testing.T) {
	if got := NewHashing("local-512").Dim(); got != 512 {
		t.Fatalf("dim = %d, want 512", got)
	}
	if got := NewHashing("hashing-9999999").Dim(); got != hashingDefaultDim {
		t.Fatalf("out-of-range should fall back, got %d", got)
	}
}

func TestFromSpecRouting(t *testing.T) {
	if _, err := FromSpec("gemini", "text-embedding-004", "", ""); err != ErrNeedsAdapter {
		t.Fatalf("gemini without adapter: err = %v", err)
	}
	if _, err := FromSpec("openai_compat", "nomic", "", ""); err != ErrNoBaseURL {
		t.Fatalf("openai_compat without url: err = %v", err)
	}
	if _, err := FromSpec("bogus", "", "", ""); err != ErrUnknownProvider {
		t.Fatalf("bogus provider: err = %v", err)
	}
	e, err := FromSpec("local", "", "", "")
	if err != nil || e == nil {
		t.Fatalf("local: %v", err)
	}

	RegisterAdapter(func(model string) (Embedder, error) { return NewHashing(model), nil })
	defer RegisterAdapter(nil)
	if _, err := FromSpec("gemini", "local-128", "", ""); err != nil {
		t.Fatalf("gemini with adapter: %v", err)
	}
}

func TestOpenAICompatEmbedder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req oaEmbedReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		var resp oaEmbedResp
		for range req.Input {
			resp.Data = append(resp.Data, struct {
				Embedding []float32 `json:"embedding"`
			}{Embedding: []float32{0.1, 0.2, 0.3}})
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	e, err := NewOpenAICompat(srv.URL, "test-model", "")
	if err != nil {
		t.Fatal(err)
	}
	vs, err := e.Embed(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 2 || len(vs[0]) != 3 {
		t.Fatalf("bad shape: %v", vs)
	}
	if e.Dim() != 3 {
		t.Fatalf("dim learned = %d, want 3", e.Dim())
	}
}

func TestNVIDIAEmbedderSendsRetrievalExtras(t *testing.T) {
	var reqs []oaEmbedReq
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		var req oaEmbedReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		reqs = append(reqs, req)
		var resp oaEmbedResp
		for range req.Input {
			resp.Data = append(resp.Data, struct {
				Embedding []float32 `json:"embedding"`
			}{Embedding: make([]float32, NVIDIADimensions)})
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	e, err := FromSpec("nvidia", "", srv.URL, "nvapi-test")
	if err != nil {
		t.Fatal(err)
	}
	if e.Model() != NVIDIAModel {
		t.Fatalf("default model = %q", e.Model())
	}
	inputs := make([]string, nvidiaBatchSize+1)
	vs, err := e.Embed(context.Background(), inputs)
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != len(inputs) || e.Dim() != NVIDIADimensions {
		t.Fatalf("got %d vectors, dim %d", len(vs), e.Dim())
	}
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2 (batch size %d)", len(reqs), nvidiaBatchSize)
	}
	r := reqs[0]
	if r.InputType != "passage" || r.Dimensions != NVIDIADimensions || r.Truncate != "END" {
		t.Fatalf("extras not sent: %+v", r)
	}
	if auth != "Bearer nvapi-test" {
		t.Fatalf("auth header = %q", auth)
	}

	q, ok := e.(QueryEmbedder)
	if !ok {
		t.Fatal("nvidia embedder has no query mode")
	}
	if _, err := q.EmbedQueries(context.Background(), []string{"q"}); err != nil {
		t.Fatal(err)
	}
	if got := reqs[len(reqs)-1].InputType; got != "query" {
		t.Fatalf("query input_type = %q, want query", got)
	}
}

func TestOpenAICompatOmitsNVIDIAExtras(t *testing.T) {
	raw, _ := json.Marshal(oaEmbedReq{Model: "m", Input: []string{"x"}})
	if string(raw) != `{"model":"m","input":["x"]}` {
		t.Fatalf("plain request carries extras: %s", raw)
	}
}
