package tools

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
)

// Registry manages all available tools and converts them to Anthropic's format
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new empty tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) (Tool, bool) {
	tool, exists := r.tools[name]
	return tool, exists
}

// Execute runs a tool by name with the given input
func (r *Registry) Execute(ctx context.Context, name string, input map[string]interface{}) (string, error) {
	tool, exists := r.Get(name)
	if !exists {
		return "", fmt.Errorf("tool not found: %s", name)
	}

	return tool.Execute(ctx, input)
}

// ToAnthropicTools converts all registered tools to Anthropic's ToolParam format
func (r *Registry) ToAnthropicTools() []anthropic.ToolParam {
	tools := make([]anthropic.ToolParam, 0, len(r.tools))

	for _, tool := range r.tools {
		// Convert map[string]interface{} to interface{}
		schema := tool.InputSchema()
		tools = append(tools, anthropic.ToolParam{
			Name:        anthropic.F(tool.Name()),
			Description: anthropic.F(tool.Description()),
			InputSchema: anthropic.F[interface{}](schema),
		})
	}

	return tools
}
