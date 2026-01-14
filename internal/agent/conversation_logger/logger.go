package conversation_logger

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// Logger handles conversation logging to conversation.log file
type Logger struct {
	file *os.File
}

// NewLogger creates a new conversation logger that writes to conversation.log
func NewLogger(workingDir string) (*Logger, error) {
	logPath := workingDir + "/conversation.log"
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open conversation log: %w", err)
	}

	return &Logger{
		file: file,
	}, nil
}

// Close closes the conversation log file
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// LogOutgoingUserMessage logs a user message being sent to the API
func (l *Logger) LogOutgoingUserMessage(content string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(l.file, "\n[%s] MESSAGE TO API: user\n", timestamp)
	fmt.Fprintf(l.file, "ROLE: user\n")
	fmt.Fprintf(l.file, "CONTENT:\n")
	fmt.Fprintf(l.file, "  [0] TEXT:\n")
	// Indent multi-line content
	indented := indentMultiline(content, 4)
	fmt.Fprintf(l.file, "%s\n", indented)
}

// LogIncomingAPIResponse logs an API response with full metadata
func (l *Logger) LogIncomingAPIResponse(response *anthropic.Message) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(l.file, "\n[%s] MESSAGE FROM API: assistant\n", timestamp)
	fmt.Fprintf(l.file, "MESSAGE_ID: %s\n", response.ID)
	fmt.Fprintf(l.file, "MODEL: %s\n", response.Model)
	fmt.Fprintf(l.file, "STOP_REASON: %s\n", response.StopReason)
	fmt.Fprintf(l.file, "USAGE:\n")
	fmt.Fprintf(l.file, "%s", formatUsage(response.Usage))
	fmt.Fprintf(l.file, "CONTENT:\n")
	fmt.Fprintf(l.file, "%s", formatContentBlocks(response.Content))
}

// LogOutgoingToolResults logs tool results being sent to the API
func (l *Logger) LogOutgoingToolResults(results []anthropic.ContentBlockParamUnion) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(l.file, "\n[%s] MESSAGE TO API: user (tool results)\n", timestamp)
	fmt.Fprintf(l.file, "ROLE: user\n")
	fmt.Fprintf(l.file, "CONTENT:\n")
	fmt.Fprintf(l.file, "%s", formatToolResultBlocks(results))
}

// formatUsage formats the usage statistics
func formatUsage(usage anthropic.Usage) string {
	return fmt.Sprintf("  INPUT_TOKENS: %d\n  OUTPUT_TOKENS: %d\n",
		usage.InputTokens, usage.OutputTokens)
}

// formatContentBlocks formats content blocks from API response
func formatContentBlocks(blocks []anthropic.ContentBlock) string {
	var result strings.Builder
	for i, block := range blocks {
		switch block.Type {
		case anthropic.ContentBlockTypeText:
			result.WriteString(fmt.Sprintf("  [%d] TEXT:\n", i))
			indented := indentMultiline(block.Text, 4)
			result.WriteString(indented)
			result.WriteString("\n")
		case anthropic.ContentBlockTypeToolUse:
			result.WriteString(fmt.Sprintf("  [%d] TOOL_USE:\n", i))
			result.WriteString(fmt.Sprintf("    NAME: %s\n", block.Name))
			result.WriteString(fmt.Sprintf("    ID: %s\n", block.ID))
			result.WriteString("    INPUT:\n")
			result.WriteString(formatToolInput(block.Input, 6))
		}
	}
	return result.String()
}

// formatToolInput formats tool input as nested key-value pairs (not JSON)
func formatToolInput(input json.RawMessage, indent int) string {
	var data map[string]interface{}
	if err := json.Unmarshal(input, &data); err != nil {
		// If it's not an object, just show the raw value
		return strings.Repeat(" ", indent) + string(input) + "\n"
	}

	return formatMap(data, indent)
}

// formatMap recursively formats a map as key-value pairs
func formatMap(data map[string]interface{}, indent int) string {
	var result strings.Builder
	for key, value := range data {
		prefix := strings.Repeat(" ", indent)
		switch v := value.(type) {
		case map[string]interface{}:
			result.WriteString(fmt.Sprintf("%s%s:\n", prefix, key))
			result.WriteString(formatMap(v, indent+2))
		case []interface{}:
			result.WriteString(fmt.Sprintf("%s%s:\n", prefix, key))
			result.WriteString(formatArray(v, indent+2))
		case string:
			// Multi-line strings need indentation
			if strings.Contains(v, "\n") {
				result.WriteString(fmt.Sprintf("%s%s:\n", prefix, key))
				indented := indentMultiline(v, indent+2)
				result.WriteString(indented)
				result.WriteString("\n")
			} else {
				result.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, key, v))
			}
		default:
			result.WriteString(fmt.Sprintf("%s%s: %v\n", prefix, key, v))
		}
	}
	return result.String()
}

// formatArray formats an array
func formatArray(data []interface{}, indent int) string {
	var result strings.Builder
	for i, value := range data {
		prefix := strings.Repeat(" ", indent)
		switch v := value.(type) {
		case map[string]interface{}:
			result.WriteString(fmt.Sprintf("%s[%d]:\n", prefix, i))
			result.WriteString(formatMap(v, indent+2))
		case string:
			result.WriteString(fmt.Sprintf("%s[%d]: %s\n", prefix, i, v))
		default:
			result.WriteString(fmt.Sprintf("%s[%d]: %v\n", prefix, i, v))
		}
	}
	return result.String()
}

// formatToolResultBlocks formats tool result blocks
func formatToolResultBlocks(blocks []anthropic.ContentBlockParamUnion) string {
	var result strings.Builder
	for i, block := range blocks {
		// Extract tool result content using type assertion
		if toolResult, ok := block.(anthropic.ToolResultBlockParam); ok {
			result.WriteString(fmt.Sprintf("  [%d] TOOL_RESULT:\n", i))
			result.WriteString(fmt.Sprintf("    TOOL_USE_ID: %s\n", toolResult.ToolUseID.Value))
			result.WriteString(fmt.Sprintf("    IS_ERROR: %t\n", toolResult.IsError.Value))
			result.WriteString("    CONTENT:\n")

			// The NewToolResultBlock creates a param with string content directly
			// Content field is []ToolResultBlockParamContentUnion but when created with
			// NewToolResultBlock(id, content string, isError), it stores the string
			// We need to access it through the Content field
			contentBlocks := toolResult.Content.Value
			if len(contentBlocks) > 0 {
				// The first item should be a text block with our content
				if textBlock, ok := contentBlocks[0].(anthropic.TextBlockParam); ok {
					indented := indentMultiline(textBlock.Text.Value, 6)
					result.WriteString(indented)
					result.WriteString("\n")
				}
			}
		}
	}
	return result.String()
}

// indentMultiline indents all lines of a multi-line string
func indentMultiline(text string, spaces int) string {
	lines := strings.Split(text, "\n")
	prefix := strings.Repeat(" ", spaces)
	var result strings.Builder
	for i, line := range lines {
		result.WriteString(prefix)
		result.WriteString(line)
		if i < len(lines)-1 {
			result.WriteString("\n")
		}
	}
	return result.String()
}
