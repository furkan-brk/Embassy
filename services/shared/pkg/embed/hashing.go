// Offline embedder that needs no model.

package embed

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// hashingDefaultDim is the vector size when the model id doesn't encode one.
const hashingDefaultDim = 256

// hashingEmbedder is a feature-hashing bag-of-words vectorizer: tokenise →
// hash each token into one of Dim buckets (signed) → L2-normalise. No network,
// no credentials, deterministic. Real lexical similarity; not semantic.
type hashingEmbedder struct {
	dim int
}

// NewHashing builds a hashing embedder. model may be "" (→ 256 dims) or
// "hashing-<n>" / "local-<n>" to request n dimensions.
func NewHashing(model string) Embedder {
	dim := hashingDefaultDim
	if i := strings.LastIndexByte(model, '-'); i >= 0 {
		if n := atoiSafe(model[i+1:]); n >= 32 && n <= 4096 {
			dim = n
		}
	}
	return &hashingEmbedder{dim: dim}
}

func (h *hashingEmbedder) Model() string { return "local-hashing" }
func (h *hashingEmbedder) Dim() int      { return h.dim }

func (h *hashingEmbedder) Embed(_ context.Context, inputs []string) ([][]float32, error) {
	out := make([][]float32, len(inputs))
	for i, s := range inputs {
		out[i] = h.vec(s)
	}
	return out, nil
}

func (h *hashingEmbedder) vec(s string) []float32 {
	v := make([]float32, h.dim)
	for _, tok := range tokenize(s) {
		hh := fnv.New32a()
		_, _ = hh.Write([]byte(tok))
		sum := hh.Sum32()
		bucket := int(sum % uint32(h.dim))
		// sign from a different bit so collisions can cancel
		if sum&0x80000000 != 0 {
			v[bucket] -= 1
		} else {
			v[bucket] += 1
		}
	}
	// L2 normalise
	var norm float64
	for _, x := range v {
		norm += float64(x) * float64(x)
	}
	norm = math.Sqrt(norm)
	if norm == 0 {
		return v
	}
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v
}

// tokenize lower-cases and splits on non-alphanumeric runes; rune-aware so
// Turkish text tokenises correctly.
func tokenize(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	// drop 1-char tokens (mostly noise)
	out := fields[:0]
	for _, f := range fields {
		if len([]rune(f)) > 1 {
			out = append(out, f)
		}
	}
	return out
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		n = n*10 + int(r-'0')
	}
	return n
}
