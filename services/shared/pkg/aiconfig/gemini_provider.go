// Gemini as a chat provider.

package aiconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/llm"
)

// geminiChatProvider is a stdlib llm.Provider over Gemini's generateContent
// REST API (the Generative Language API, not Vertex — Vertex needs OAuth2 ADC
// rather than a bearer key, out of scope for an admin base-URL+key override).
// Ported from lore-service's v3.77 geminiDistiller, generalized to implement
// llm.Provider so any chat slot can select "gemini" as an override, not just
// Lore's distiller.
type geminiChatProvider struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

func newGeminiChatProvider(apiKey, baseURL, model string) *geminiChatProvider {
	return &geminiChatProvider{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(orDefault(baseURL, geminiDefaultBase), "/"),
		model:   orDefault(model, "gemini-2.5-flash"),
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

func (g *geminiChatProvider) Name() string  { return "gemini" }
func (g *geminiChatProvider) Model() string { return g.model }

func (g *geminiChatProvider) Complete(ctx context.Context, system, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{{
			"role":  "user",
			"parts": []map[string]any{{"text": system + "\n\n" + prompt}},
		}},
	})
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", g.baseURL, g.model, g.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("gemini API error %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("gemini parse: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("gemini: empty response")
	}
	var sb strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		sb.WriteString(p.Text)
	}
	return sb.String(), nil
}

// CompleteWithTools is not implemented for the admin-config Gemini path —
// Gemini's function-calling wire shape is not a drop-in translation the way
// OpenAI-compat's is (see llm.NewOpenAICompat), and no slot that needs
// tool-use (assistant.chat, legend.agent) lists "gemini" as a sensible
// choice in practice. Returning an error rather than a silent single-turn
// degradation keeps a misconfiguration visible.
func (g *geminiChatProvider) CompleteWithTools(ctx context.Context, system string, msgs []llm.Message, tools []llm.Tool) (*llm.Response, error) {
	return nil, errors.New("aiconfig: the gemini provider does not support tool-use — pick anthropic or openai_compat for this slot")
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
