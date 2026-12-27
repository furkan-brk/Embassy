// Lets a provider stand in for older one-method interfaces.

package llm

import "context"

// Completer matches mcpbase.ClaudeClient (services/mcpbase-service/mcpbase/service.go).
type Completer interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// Inference matches embassy.InferenceClient (services/embassy-service/embassy/infer.go).
type Inference interface {
	Complete(ctx context.Context, system, user string) (string, error)
}

type completerAdapter struct{ p Provider }

func (a completerAdapter) Complete(ctx context.Context, prompt string) (string, error) {
	return a.p.Complete(ctx, "", prompt)
}

type inferenceAdapter struct{ p Provider }

func (a inferenceAdapter) Complete(ctx context.Context, system, user string) (string, error) {
	return a.p.Complete(ctx, system, user)
}

// AsCompleter bridges a Provider to the one-method prompt-only seam. Returns
// nil for a nil Provider so callers can keep their "nil means disabled" checks.
func AsCompleter(p Provider) Completer {
	if p == nil {
		return nil
	}
	return completerAdapter{p}
}

// AsInference bridges a Provider to the one-method system+user seam. Returns
// nil for a nil Provider.
func AsInference(p Provider) Inference {
	if p == nil {
		return nil
	}
	return inferenceAdapter{p}
}
