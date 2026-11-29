package llm

import "encoding/json"

type Role string

const (
	RoleUser      Role = "user"
	RoleSystem    Role = "system"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

type toolCall struct {
	ID      string
	Name    string
	Argument json.RawMessage
}
