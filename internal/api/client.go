package api

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Client wraps the Anthropic SDK client
type Client struct {
	client *anthropic.Client
	model  string
}

// NewClient creates a new Anthropic API client
func NewClient(apiKey string, model string) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key cannot be empty")
	}

	if model == "" {
		return nil, fmt.Errorf("model cannot be empty")
	}

	client := anthropic.NewClient(option.WithAPIKey(apiKey))

	return &Client{
		client: client,
		model:  model,
	}, nil
}

// CreateMessage sends a message to the Anthropic API with tool support
func (c *Client) CreateMessage(
	ctx context.Context,
	messages []anthropic.MessageParam,
	tools []anthropic.ToolParam,
	maxTokens int,
) (*anthropic.Message, error) {
	params := anthropic.MessageNewParams{
		Model:     anthropic.F(c.model),
		MaxTokens: anthropic.Int(int64(maxTokens)),
		Messages:  anthropic.F(messages),
	}

	// Only add tools if we have any
	if len(tools) > 0 {
		params.Tools = anthropic.F(tools)
	}

	message, err := c.client.Messages.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("API call failed: %w", err)
	}

	return message, nil
}
