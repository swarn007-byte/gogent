package agent

import (
	"context"
	"errors"

	"gogent/core/llm"
)

// Config allows external packages to configure the agent.
type Config struct {
	Name         string
	Instructions string
	Model        llm.Model
}

// Agent keeps its internal fields private so callers
// can't directly modify them after initialization.
type Agent struct {
	name         string
	instructions string
	model        llm.Model
}

// New creates and initializes a new instance of Agent.
func New(cfg Config) (*Agent, error) {

	if cfg.Name == "" {
		return nil, errors.New("agent name is required")
	}

	if cfg.Model == nil {
		return nil, errors.New("model is required")
	}

	return &Agent{
		name:         cfg.Name,
		instructions: cfg.Instructions,
		model:        cfg.Model,
	}, nil
}

// Generate prepares the LLM request and delegates
// execution to the configured model.
func (a *Agent) Generate(ctx context.Context, prompt string) (*llm.Response, error) {

	req := llm.Request{
		Messages: []llm.Message{
			{
				Role:    llm.RoleSystem,
				Content: a.instructions,
			},
			{
				Role:    llm.RoleUser,
				Content: prompt,
			},
		},
	}

	return a.model.Generate(ctx, &req)
}
