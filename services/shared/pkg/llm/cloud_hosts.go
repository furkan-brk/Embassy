// Tells whether a model endpoint is a public cloud service.

package llm

import (
	"net/url"
	"strings"
)

// cloudLLMHosts are hosted model APIs that speak the OpenAI wire format. On an
// Embassy node a base URL pointing at one of them is a cloud provider and
// needs EMBASSY_LLM_CLOUD_ENABLED=true (F-EXE-01, FR-E3). A host matches
// exactly or as a subdomain ("eu.api.openai.com" matches "api.openai.com").
var cloudLLMHosts = []string{
	"api.openai.com",
	"openai.azure.com",
	"api.anthropic.com",
	"generativelanguage.googleapis.com",
	"aiplatform.googleapis.com",
	"openrouter.ai",
	"api.groq.com",
	"api.together.xyz",
	"api.together.ai",
	"api.mistral.ai",
	"api.deepseek.com",
	"api.fireworks.ai",
	"api.perplexity.ai",
	"integrate.api.nvidia.com",
	"api.x.ai",
	"api.cohere.com",
}

// IsCloudLLMEndpoint reports whether baseURL points at a known hosted model API.
// An unparsable URL is not treated as cloud here; NewOpenAICompat rejects it.
func IsCloudLLMEndpoint(baseURL string) bool {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return false
	}
	for _, h := range cloudLLMHosts {
		if host == h || strings.HasSuffix(host, "."+h) {
			return true
		}
	}
	return false
}
