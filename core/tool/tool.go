package tool

import "errors"

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry{
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(t Tool) error {
	if t == nil {
		return errors.New("tool cannot be nil")
	}

	name := t.Name()

	if name == "" {
		return errors.New("tool name cannot be empty")
	}

	if _, exists := r.tools[name]; exists {
		return errors.New("tool already registered")
	}

	r.tools[name] = t
	return nil
}
