package llm

import "context"

type Model interface {
	ModelID() string
	Generate(ctx context.Context, req *Request) (*Response, error)
}
