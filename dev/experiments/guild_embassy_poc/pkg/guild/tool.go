// The tool interface.

package guild

import (
	"context"
	"errors"
)

// AgentTool defines the interface for callable Agent-as-a-Tool / RPC capabilities.
type AgentTool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error)
}

// FunctionalTool is an in-memory implementation of AgentTool using a closure handler.
type FunctionalTool struct {
	name        string
	description string
	handler     func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error)
}

// NewFunctionalTool creates a new FunctionalTool instance.
func NewFunctionalTool(
	name string,
	description string,
	handler func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error),
) (*FunctionalTool, error) {
	if name == "" {
		return nil, errors.New("tool name cannot be empty")
	}
	if handler == nil {
		return nil, errors.New("tool handler cannot be nil")
	}
	return &FunctionalTool{
		name:        name,
		description: description,
		handler:     handler,
	}, nil
}

// Name returns the identifier of the tool.
func (f *FunctionalTool) Name() string {
	return f.name
}

// Description returns the tool's human-readable description.
func (f *FunctionalTool) Description() string {
	return f.description
}

// Execute invokes the tool handler with the caller ID and input payload.
func (f *FunctionalTool) Execute(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
	if f.handler == nil {
		return nil, errors.New("uninitialized tool handler")
	}
	return f.handler(ctx, callerAgentID, input)
}
