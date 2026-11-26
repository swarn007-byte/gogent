package mockllm

import(
	"context"
	"gogent/core/llm"
)

type MockModel struct {
	response string
}

func New(response string) *MockModel {
	return &MockModel{
		response: response,
	}
}

func (m *MockModel) ModelID() string {
	return "mock"

}

func (m *MockModel) Generate(ctx context.Context, req *llm.Request) (*llm.Response, error) {
	return &llm.Response{
    Text: m.response,
	}, nil