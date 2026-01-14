package tools

import "context"

// Tool defines the interface that all tools must implement
type Tool interface {
	// Name returns the tool's unique identifier
	Name() string

	// Description returns a human-readable description of what the tool does
	Description() string

	// InputSchema returns a JSON schema describing the tool's input parameters
	InputSchema() map[string]interface{}

	// Execute runs the tool with the given input and returns the result
	Execute(ctx context.Context, input map[string]interface{}) (string, error)
}
