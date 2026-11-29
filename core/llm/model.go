package llm

import (
	"context"

	"go.uber.org/mock/mockgen/model"
)

type ToolDefinition struct {
	Name        string
	Description string
}

type Model interface {
	ModelID() string
	Generate(ctx context.Context, req *Request) (*Response, error)
}
type Request struct {
	Messages []Message
	Tools    []ToolDefinition
}

type Response struct {
	Text string
	Tools []ToolDefinition
}

type Model interface{
	ModelID() string
	Generate(ctx context.Context, req *Request) (*Response, error)
}
