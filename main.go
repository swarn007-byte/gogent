package main

import (
	"context"
	"fmt"
	"gogent/core/llm"
	"gogent/providers/mockllm"
)

func main() {
	var model llm.Model = mockllm.New("hi from gogent")

	ctx := context.Background()

	req := llm.Request{
		Messages: []llm.Message{
			{
				Role:    llm.RoleUser,
				Content: "Explain Golang",
			},
		},
	}
	resp, err := model.Generate(ctx, &req)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Response:", resp.Text)

}
