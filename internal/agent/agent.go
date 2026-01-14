package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/narkaTee/go-ai-agent/internal/agent/conversation_logger"
	"github.com/narkaTee/go-ai-agent/internal/api"
	"github.com/narkaTee/go-ai-agent/internal/tools"
	"github.com/narkaTee/go-ai-agent/internal/tools/file"
	"github.com/narkaTee/go-ai-agent/internal/ui"
)

// Agent represents the AI coding agent
type Agent struct {
	client             *api.Client
	tools              *tools.Registry
	conversation       []anthropic.MessageParam
	config             *Config
	logger             *log.Logger
	logFile            *os.File
	conversationLogger *conversation_logger.Logger
}

// NewAgent creates a new agent with the given configuration
func NewAgent(config *Config) (*Agent, error) {
	// Create API client
	client, err := api.NewClient(config.APIKey, config.Model)
	if err != nil {
		return nil, fmt.Errorf("failed to create API client: %w", err)
	}

	// Create tool registry and register file tools
	registry := tools.NewRegistry()
	registry.Register(file.NewReadFileTool(config.WorkingDir))
	registry.Register(file.NewWriteFileTool(config.WorkingDir))
	registry.Register(file.NewListFilesTool(config.WorkingDir))

	// Open log file
	logPath := config.WorkingDir + "/agent.log"
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	// Create logger
	logger := log.New(logFile, "", 0) // No prefix, we'll format ourselves

	// Create conversation logger
	convLogger, err := conversation_logger.NewLogger(config.WorkingDir)
	if err != nil {
		logFile.Close()
		return nil, fmt.Errorf("failed to create conversation logger: %w", err)
	}

	return &Agent{
		client:             client,
		tools:              registry,
		conversation:       []anthropic.MessageParam{},
		config:             config,
		logger:             logger,
		logFile:            logFile,
		conversationLogger: convLogger,
	}, nil
}

// Close closes the agent and its resources
func (a *Agent) Close() error {
	var err error
	if a.conversationLogger != nil {
		if closeErr := a.conversationLogger.Close(); closeErr != nil {
			err = closeErr
		}
	}
	if a.logFile != nil {
		if closeErr := a.logFile.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	return err
}

// ProcessMessage processes a user message and handles the conversation loop
func (a *Agent) ProcessMessage(ctx context.Context, userInput string) error {
	// Log user input
	a.logSeparator()
	a.logger.Printf("[%s] USER MESSAGE\n", time.Now().Format("2006-01-02 15:04:05"))
	a.logger.Printf("%s\n", userInput)

	// Add user message to conversation
	a.conversation = append(a.conversation, CreateUserMessage(userInput))

	// Point 1: Log outgoing user message to conversation log
	a.conversationLogger.LogOutgoingUserMessage(userInput)

	// Loop until we get a final response (no more tool calls)
	for {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Call API with current conversation and available tools
		response, err := a.client.CreateMessage(
			ctx,
			a.conversation,
			a.tools.ToAnthropicTools(),
			a.config.MaxTokens,
		)
		if err != nil {
			return fmt.Errorf("API call failed: %w", err)
		}

		// Point 2: Log incoming API response to conversation log
		a.conversationLogger.LogIncomingAPIResponse(response)

		// Log API response
		a.logger.Printf("\n[%s] API RESPONSE\n", time.Now().Format("2006-01-02 15:04:05"))
		a.logger.Printf("Model: %s\n", response.Model)
		a.logger.Printf("Stop Reason: %s\n", response.StopReason)
		a.logger.Printf("Input Tokens: %d, Output Tokens: %d\n", response.Usage.InputTokens, response.Usage.OutputTokens)

		// Add assistant's response to conversation history
		// We need to reconstruct the content blocks in the proper format
		var assistantContent []anthropic.ContentBlockParamUnion
		for _, block := range response.Content {
			switch block.Type {
			case anthropic.ContentBlockTypeText:
				assistantContent = append(assistantContent, anthropic.NewTextBlock(block.Text))
			case anthropic.ContentBlockTypeToolUse:
				// Use the helper function to create tool use block
				assistantContent = append(assistantContent, anthropic.NewToolUseBlockParam(block.ID, block.Name, block.Input))
			}
		}
		a.conversation = append(a.conversation, anthropic.NewAssistantMessage(assistantContent...))

		// Store the stop reason to know if we should continue
		stopReason := response.StopReason

		// Process response content blocks
		hasToolUse := false
		var toolResults []anthropic.ContentBlockParamUnion

		for _, block := range response.Content {
			switch block.Type {
			case anthropic.ContentBlockTypeText:
				// Log text block
				a.logger.Printf("\nContent Block [TEXT]:\n%s\n", block.Text)

				// Display text content to user
				ui.PrintAssistantMessage(block.Text)

			case anthropic.ContentBlockTypeToolUse:
				hasToolUse = true

				a.logger.Printf("%s", block.Input)
				// Extract tool input (fields are directly on ContentBlock)
				input, err := ExtractToolInput(block)
				if err != nil {
					a.logger.Printf("\nERROR: Failed to parse tool input: %v\n", err)
					ui.PrintError(fmt.Errorf("failed to parse tool input: %w", err))
					toolResults = append(toolResults, anthropic.NewToolResultBlock(
						block.ID,
						fmt.Sprintf("Error: failed to parse tool input: %v", err),
						true,
					))
					continue
				}

				// Log tool call
				inputJSON, _ := json.MarshalIndent(input, "  ", "  ")
				a.logger.Printf("\nContent Block [TOOL_USE]:\n")
				a.logger.Printf("  Tool: %s\n", block.Name)
				a.logger.Printf("  ID: %s\n", block.ID)
				a.logger.Printf("  Input:\n  %s\n", string(inputJSON))

				// Display tool execution
				ui.PrintToolExecution(block.Name, input)

				// Execute tool
				result, err := a.tools.Execute(ctx, block.Name, input)
				isError := err != nil

				if isError {
					result = fmt.Sprintf("Error: %v", err)
					a.logger.Printf("\nTOOL RESULT [ERROR]:\n%s\n", result)
					ui.PrintError(err)
				} else {
					// Log successful result (truncate if too long)
					resultToLog := result
					if len(resultToLog) > 500 {
						resultToLog = resultToLog[:500] + "\n... (truncated, " + fmt.Sprintf("%d", len(result)) + " bytes total)"
					}
					a.logger.Printf("\nTOOL RESULT [SUCCESS]:\n%s\n", resultToLog)
				}

				// Collect tool result
				toolResults = append(toolResults, anthropic.NewToolResultBlock(
					block.ID,
					result,
					isError,
				))
			}
		}

		// If no tool use (or end_turn), we're done
		if !hasToolUse || stopReason == "end_turn" {
			break
		}

		// Point 3: Log outgoing tool results to conversation log
		if len(toolResults) > 0 {
			a.conversationLogger.LogOutgoingToolResults(toolResults)
		}

		// Add tool results as user message and loop again
		a.conversation = append(a.conversation, anthropic.NewUserMessage(toolResults...))
	}

	return nil
}

// logSeparator writes a separator line to the log
func (a *Agent) logSeparator() {
	a.logger.Println("\n" + "================================================================================")
}

// RunInteractive runs the agent in interactive mode
func (a *Agent) RunInteractive(ctx context.Context) error {
	scanner := bufio.NewScanner(os.Stdin)

	// Log session start
	a.logger.Printf("\n\n")
	a.logger.Printf("================================================================================\n")
	a.logger.Printf("[%s] NEW SESSION STARTED\n", time.Now().Format("2006-01-02 15:04:05"))
	a.logger.Printf("Model: %s\n", a.config.Model)
	a.logger.Printf("Working Directory: %s\n", a.config.WorkingDir)
	a.logger.Printf("================================================================================\n")

	ui.PrintWelcome()

	for {
		// Print prompt
		fmt.Print("\n> ")

		// Read user input
		if !scanner.Scan() {
			// EOF or error
			break
		}

		input := scanner.Text()
		if input == "" {
			continue
		}

		// Process the message
		if err := a.ProcessMessage(ctx, input); err != nil {
			ui.PrintError(err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error: %w", err)
	}

	return nil
}
