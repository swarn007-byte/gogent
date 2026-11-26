package mockllm

import (
	"context" // r3ceivin the context associated with current execution
	"gogent/core/llm"
)

type MockModel struct {
	response string // response in lowercase is a form of encapsulation
}

func New(response string) *MockModel { //creates and initialise new instance of mockmodel
	return &MockModel{
		response: response,
	}
}

func (m *MockModel) ModelID() string { // this is not a function its a method
	return "mock"

}

func (m *MockModel) Generate(ctx context.Context, req *llm.Request) (*llm.Response, error) {
	return &llm.Response{
		Text: m.response,
	}, nil
}
