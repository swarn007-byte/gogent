package llm

import "context"

type Model interface {
	ModelID() string
	Generate(ctx context.Context, req *Request) (*Response, error)
}
type Request struct {
	Messages []Message
}

type Response struct {
	Text string
}
