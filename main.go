package main

import (
	"context"
	"fmt"
	"gogent/core/agent"
	"gogent/core/llm"
	"gogent/providers/mockllm"
)

func main() {
	var model llm.Model = mockllm.New("hi from gogent")

	cutu, err := agent.New(agent.Config{
		Name:         "assistant",
		Instructions: "You are a helpful coding assistant.",
		Model:        model,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	ctx := context.Background()

	// req := llm.Request{
	// 	Messages: []llm.Message{
	// 		{
	// 			Role:    llm.RoleUser,
	// 			Content: "Explain Golang",
	// 		},
	// 	},
	// }

	resp, err := cutu.Generate(ctx, "Explain Golang")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Response:", resp.Text)

}
