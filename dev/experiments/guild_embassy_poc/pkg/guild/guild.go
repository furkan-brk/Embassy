// A guild: members and the life of a task.

package guild

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// Guild represents the intra-company collaboration workspace scoping agents, channels, and tasks.
type Guild struct {
	ID        string
	CompanyID string
	Name      string
	Channel   *Channel

	agents map[string]*Agent
	tasks  map[string]*models.Task
	mu     sync.RWMutex
}

// NewGuild creates and initializes a new Guild.
func NewGuild(id, companyID, name string) *Guild {
	return &Guild{
		ID:        id,
		CompanyID: companyID,
		Name:      name,
		Channel:   NewChannel(),
		agents:    make(map[string]*Agent),
		tasks:     make(map[string]*models.Task),
	}
}

// RegisterAgent registers an agent into this guild.
func (g *Guild) RegisterAgent(agent *Agent) error {
	if agent == nil {
		return fmt.Errorf("cannot register nil agent")
	}
	if agent.ID == "" {
		return fmt.Errorf("cannot register agent with empty ID")
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if agent.GuildID == "" {
		agent.GuildID = g.ID
	} else if agent.GuildID != g.ID {
		return models.ErrCrossGuildProhibited
	}

	if _, exists := g.agents[agent.ID]; exists {
		return models.ErrAgentAlreadyExists
	}

	g.agents[agent.ID] = agent

	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-reg-%s-%d", agent.ID, time.Now().UnixNano()),
		Type:      "agent_registered",
		GuildID:   g.ID,
		AgentID:   agent.ID,
		Payload:   map[string]any{"name": agent.Name, "role": agent.Role},
		Timestamp: time.Now(),
	})

	return nil
}

// GetAgent retrieves an agent by ID.
func (g *Guild) GetAgent(agentID string) (*Agent, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	agent, exists := g.agents[agentID]
	if !exists {
		return nil, models.ErrAgentNotFound
	}
	return agent, nil
}

// ListAgents returns all registered agents in this guild.
func (g *Guild) ListAgents() []*Agent {
	g.mu.RLock()
	defer g.mu.RUnlock()

	agents := make([]*Agent, 0, len(g.agents))
	for _, a := range g.agents {
		agents = append(agents, a)
	}
	return agents
}

// PublishTask adds a new task in pending state and broadcasts it via the Guild channel.
func (g *Guild) PublishTask(task *models.Task) error {
	if task == nil {
		return fmt.Errorf("cannot publish nil task")
	}
	if task.ID == "" {
		return fmt.Errorf("cannot publish task with empty ID")
	}

	g.mu.Lock()
	now := time.Now()
	task.GuildID = g.ID
	task.Status = models.TaskStatusPending
	task.RevisionID = 1
	task.CreatedAt = now
	task.UpdatedAt = now

	// Store copy
	tCopy := cloneTask(task)
	g.tasks[task.ID] = tCopy
	g.mu.Unlock()

	// Broadcast task
	g.Channel.PublishTask(tCopy)

	// Emit event
	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-task-create-%s-%d", task.ID, time.Now().UnixNano()),
		Type:      "task_created",
		GuildID:   g.ID,
		AgentID:   task.CreatorID,
		TaskID:    task.ID,
		Payload:   map[string]any{"title": task.Title, "required_capabilities": task.RequiredCapabilities},
		Timestamp: now,
	})

	return nil
}

// ClaimTask atomically claims a task for an agent using Compare-And-Swap (CAS).
// Fails with ErrTaskAlreadyClaimed if the task is not in pending status.
func (g *Guild) ClaimTask(taskID, agentID string) (*models.Task, error) {
	g.mu.Lock()
	task, exists := g.tasks[taskID]
	if !exists {
		g.mu.Unlock()
		return nil, models.ErrTaskNotFound
	}

	if _, agentExists := g.agents[agentID]; !agentExists {
		g.mu.Unlock()
		return nil, models.ErrAgentNotFound
	}

	// Atomic CAS check
	if task.Status != models.TaskStatusPending {
		g.mu.Unlock()
		return nil, models.ErrTaskAlreadyClaimed
	}

	now := time.Now()
	task.Status = models.TaskStatusClaimed
	task.AssigneeID = agentID
	task.RevisionID++
	task.UpdatedAt = now

	res := cloneTask(task)
	g.mu.Unlock()

	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-task-claim-%s-%d", taskID, time.Now().UnixNano()),
		Type:      "task_claimed",
		GuildID:   g.ID,
		AgentID:   agentID,
		TaskID:    taskID,
		Payload:   map[string]any{"status": string(models.TaskStatusClaimed), "revision_id": task.RevisionID},
		Timestamp: now,
	})

	return res, nil
}

// StartTask transitions a claimed task to in_progress.
func (g *Guild) StartTask(taskID, agentID string) (*models.Task, error) {
	g.mu.Lock()
	task, exists := g.tasks[taskID]
	if !exists {
		g.mu.Unlock()
		return nil, models.ErrTaskNotFound
	}

	if task.AssigneeID != agentID {
		g.mu.Unlock()
		return nil, models.ErrUnauthorized
	}

	if task.Status != models.TaskStatusClaimed {
		g.mu.Unlock()
		return nil, fmt.Errorf("%w: cannot start task in status %s", models.ErrInvalidTaskState, task.Status)
	}

	now := time.Now()
	task.Status = models.TaskStatusInProgress
	task.RevisionID++
	task.UpdatedAt = now

	res := cloneTask(task)
	g.mu.Unlock()

	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-task-start-%s-%d", taskID, time.Now().UnixNano()),
		Type:      "task_started",
		GuildID:   g.ID,
		AgentID:   agentID,
		TaskID:    taskID,
		Payload:   map[string]any{"status": string(models.TaskStatusInProgress)},
		Timestamp: now,
	})

	return res, nil
}

// CompleteTask marks a task as completed with output results.
func (g *Guild) CompleteTask(taskID, agentID string, result map[string]any) error {
	g.mu.Lock()
	task, exists := g.tasks[taskID]
	if !exists {
		g.mu.Unlock()
		return models.ErrTaskNotFound
	}

	if task.AssigneeID != agentID {
		g.mu.Unlock()
		return models.ErrUnauthorized
	}

	if task.Status != models.TaskStatusInProgress && task.Status != models.TaskStatusClaimed {
		g.mu.Unlock()
		return fmt.Errorf("%w: cannot complete task in status %s", models.ErrInvalidTaskState, task.Status)
	}

	now := time.Now()
	task.Status = models.TaskStatusCompleted
	task.Result = result
	task.CompletedAt = &now
	task.RevisionID++
	task.UpdatedAt = now

	g.mu.Unlock()

	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-task-complete-%s-%d", taskID, time.Now().UnixNano()),
		Type:      "task_completed",
		GuildID:   g.ID,
		AgentID:   agentID,
		TaskID:    taskID,
		Payload:   map[string]any{"result": result},
		Timestamp: now,
	})

	return nil
}

// FailTask marks a task as failed with an error message.
func (g *Guild) FailTask(taskID, agentID, errorMsg string) error {
	g.mu.Lock()
	task, exists := g.tasks[taskID]
	if !exists {
		g.mu.Unlock()
		return models.ErrTaskNotFound
	}

	if task.AssigneeID != agentID {
		g.mu.Unlock()
		return models.ErrUnauthorized
	}

	if task.Status == models.TaskStatusCompleted || task.Status == models.TaskStatusFailed {
		g.mu.Unlock()
		return fmt.Errorf("%w: task already finalized with status %s", models.ErrInvalidTaskState, task.Status)
	}

	now := time.Now()
	task.Status = models.TaskStatusFailed
	task.ErrorMessage = errorMsg
	task.RevisionID++
	task.UpdatedAt = now

	g.mu.Unlock()

	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-task-fail-%s-%d", taskID, time.Now().UnixNano()),
		Type:      "task_failed",
		GuildID:   g.ID,
		AgentID:   agentID,
		TaskID:    taskID,
		Payload:   map[string]any{"error": errorMsg},
		Timestamp: now,
	})

	return nil
}

// GetTask returns a copy of the task by ID.
func (g *Guild) GetTask(taskID string) (*models.Task, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	task, exists := g.tasks[taskID]
	if !exists {
		return nil, models.ErrTaskNotFound
	}
	return cloneTask(task), nil
}

// ListTasks returns all tasks in this guild.
func (g *Guild) ListTasks() []*models.Task {
	g.mu.RLock()
	defer g.mu.RUnlock()

	tasks := make([]*models.Task, 0, len(g.tasks))
	for _, t := range g.tasks {
		tasks = append(tasks, cloneTask(t))
	}
	return tasks
}

// CallAgentTool executes an Agent-as-a-Tool RPC invocation between two agents in this guild.
// Enforces that both caller and target are active members of the same guild.
func (g *Guild) CallAgentTool(ctx context.Context, callerAgentID, targetAgentID, toolName string, input map[string]any) (map[string]any, error) {
	g.mu.RLock()
	caller, callerExists := g.agents[callerAgentID]
	if !callerExists || caller.GuildID != g.ID {
		g.mu.RUnlock()
		return nil, models.ErrUnauthorized
	}

	target, targetExists := g.agents[targetAgentID]
	if !targetExists || target.GuildID != g.ID {
		g.mu.RUnlock()
		return nil, models.ErrAgentNotFound
	}
	g.mu.RUnlock()

	tool, err := target.GetTool(toolName)
	if err != nil {
		return nil, models.ErrToolNotFound
	}

	now := time.Now()
	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-tool-call-%d", now.UnixNano()),
		Type:      "tool_called",
		GuildID:   g.ID,
		AgentID:   callerAgentID,
		Payload:   map[string]any{"target_agent": targetAgentID, "tool_name": toolName},
		Timestamp: now,
	})

	output, err := tool.Execute(ctx, callerAgentID, input)
	if err != nil {
		g.Channel.EmitEvent(models.GuildEvent{
			ID:        fmt.Sprintf("evt-tool-fail-%d", time.Now().UnixNano()),
			Type:      "tool_call_failed",
			GuildID:   g.ID,
			AgentID:   callerAgentID,
			Payload:   map[string]any{"target_agent": targetAgentID, "tool_name": toolName, "error": err.Error()},
			Timestamp: time.Now(),
		})
		return nil, err
	}

	g.Channel.EmitEvent(models.GuildEvent{
		ID:        fmt.Sprintf("evt-tool-success-%d", time.Now().UnixNano()),
		Type:      "tool_call_completed",
		GuildID:   g.ID,
		AgentID:   callerAgentID,
		Payload:   map[string]any{"target_agent": targetAgentID, "tool_name": toolName},
		Timestamp: time.Now(),
	})

	return output, nil
}

// cloneTask returns a detached copy of a task to guarantee thread safety.
func cloneTask(src *models.Task) *models.Task {
	if src == nil {
		return nil
	}
	dst := *src

	if src.RequiredCapabilities != nil {
		dst.RequiredCapabilities = make([]string, len(src.RequiredCapabilities))
		copy(dst.RequiredCapabilities, src.RequiredCapabilities)
	}

	if src.Payload != nil {
		dst.Payload = make(map[string]any, len(src.Payload))
		for k, v := range src.Payload {
			dst.Payload[k] = v
		}
	}

	if src.Result != nil {
		dst.Result = make(map[string]any, len(src.Result))
		for k, v := range src.Result {
			dst.Result[k] = v
		}
	}

	if src.CompletedAt != nil {
		t := *src.CompletedAt
		dst.CompletedAt = &t
	}

	return &dst
}
