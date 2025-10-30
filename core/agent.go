package core

import "context"

// ============================================================================
// Agent Interface and Type Definitions
// ============================================================================

// Agent defines a testable agent interface
type Agent[Input, Output any] interface {
	// Call executes the agent with the given input
	Call(ctx context.Context, input Input) (Output, error)
}

// AgentFunc is a function type that can be used as an Agent
type AgentFunc[Input, Output any] func(ctx context.Context, input Input) (Output, error)

// AgentAdapter adapts an AgentFunc to the Agent interface
type AgentAdapter[Input, Output any] struct {
	fn AgentFunc[Input, Output]
}

// ============================================================================
// Agent Implementation
// ============================================================================

// NewAgent creates a new Agent from a function
func NewAgent[Input, Output any](fn AgentFunc[Input, Output]) Agent[Input, Output] {
	return &AgentAdapter[Input, Output]{fn: fn}
}

// Call implements the Agent interface
func (a *AgentAdapter[Input, Output]) Call(ctx context.Context, input Input) (Output, error) {
	return a.fn(ctx, input)
}

