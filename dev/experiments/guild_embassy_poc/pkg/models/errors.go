// Shared errors of the experiment.

package models

import "errors"

// Standard domain errors for Guild and Embassy operations.
var (
	ErrTaskNotFound         = errors.New("task not found")
	ErrTaskAlreadyClaimed   = errors.New("task already claimed")
	ErrInvalidTaskState     = errors.New("invalid task state transition")
	ErrAgentNotFound        = errors.New("agent not found")
	ErrAgentAlreadyExists   = errors.New("agent already exists")
	ErrToolNotFound         = errors.New("tool not found")
	ErrToolAlreadyExists    = errors.New("tool already exists")
	ErrUnauthorized         = errors.New("unauthorized caller")
	ErrACLForbidden         = errors.New("access denied by ACL")
	ErrHITLRejected         = errors.New("operation rejected by human operator")
	ErrHITLTimeout          = errors.New("operation timed out awaiting human approval")
	ErrCrossGuildProhibited = errors.New("cross-guild operation prohibited")
	ErrChannelClosed        = errors.New("channel is closed")
)
