package tool

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry{
	return &Registry{
		tools: make(map[string]Tool),
	}
}

