// An agent and its tools.

package guild

import (
	"fmt"
	"sync"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// Agent represents an autonomous member agent within a guild.
type Agent struct {
	ID           string
	Name         string
	Role         string
	GuildID      string
	Capabilities []string

	tools map[string]AgentTool
	mu    sync.RWMutex
}

// NewAgent creates a new Agent instance.
func NewAgent(id, name, role, guildID string, capabilities []string) *Agent {
	caps := make([]string, len(capabilities))
	copy(caps, capabilities)

	return &Agent{
		ID:           id,
		Name:         name,
		Role:         role,
		GuildID:      guildID,
		Capabilities: caps,
		tools:        make(map[string]AgentTool),
	}
}

// RegisterTool registers a callable tool exposed by this agent.
func (a *Agent) RegisterTool(tool AgentTool) error {
	if tool == nil {
		return fmt.Errorf("cannot register nil tool")
	}
	name := tool.Name()
	if name == "" {
		return fmt.Errorf("cannot register tool with empty name")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if _, exists := a.tools[name]; exists {
		return models.ErrToolAlreadyExists
	}
	a.tools[name] = tool
	return nil
}

// GetTool retrieves a tool by name.
func (a *Agent) GetTool(name string) (AgentTool, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	tool, exists := a.tools[name]
	if !exists {
		return nil, models.ErrToolNotFound
	}
	return tool, nil
}

// ListTools returns a slice of all registered tools on this agent.
func (a *Agent) ListTools() []AgentTool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	tools := make([]AgentTool, 0, len(a.tools))
	for _, tool := range a.tools {
		tools = append(tools, tool)
	}
	return tools
}

// HasCapability checks if the agent possesses a specific capability.
func (a *Agent) HasCapability(capName string) bool {
	for _, c := range a.Capabilities {
		if c == capName {
			return true
		}
	}
	return false
}
