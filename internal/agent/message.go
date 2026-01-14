package agent

import (
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"
)

// CreateUserMessage creates a user message with text content
func CreateUserMessage(text string) anthropic.MessageParam {
	return anthropic.NewUserMessage(anthropic.NewTextBlock(text))
}

// CreateToolResultMessage creates a user message with tool results
func CreateToolResultMessage(toolUseID string, content string, isError bool) anthropic.MessageParam {
	return anthropic.NewUserMessage(
		anthropic.NewToolResultBlock(toolUseID, content, isError),
	)
}

// ExtractToolInput converts a content block's input to a map
func ExtractToolInput(block anthropic.ContentBlock) (map[string]interface{}, error) {
	var input map[string]interface{}

	// The Input field is a json.RawMessage, so we need to unmarshal it
	if err := json.Unmarshal(block.Input, &input); err != nil {
		return nil, err
	}

	return input, nil
}
