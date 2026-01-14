package conversation_logger

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
)

func TestNewLogger(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()

	// Create logger
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Verify file exists
	logPath := tmpDir + "/conversation.log"
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Errorf("conversation.log was not created")
	}
}

func TestLogOutgoingUserMessage(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Log a user message
	logger.LogOutgoingUserMessage("Hello, AI!")

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Check for required elements
	if !strings.Contains(output, "MESSAGE TO API: user") {
		t.Errorf("Missing 'MESSAGE TO API: user'")
	}
	if !strings.Contains(output, "ROLE: user") {
		t.Errorf("Missing 'ROLE: user'")
	}
	if !strings.Contains(output, "CONTENT:") {
		t.Errorf("Missing 'CONTENT:'")
	}
	if !strings.Contains(output, "[0] TEXT:") {
		t.Errorf("Missing '[0] TEXT:'")
	}
	if !strings.Contains(output, "Hello, AI!") {
		t.Errorf("Missing message content")
	}
}

func TestLogOutgoingUserMessageMultiline(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Log a multi-line user message
	message := "Line 1\nLine 2\nLine 3"
	logger.LogOutgoingUserMessage(message)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Each line should be indented with 4 spaces
	if !strings.Contains(output, "    Line 1\n    Line 2\n    Line 3") {
		t.Errorf("Multi-line content not properly indented. Got:\n%s", output)
	}
}

func TestLogIncomingAPIResponse(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Create a mock response
	response := &anthropic.Message{
		ID:         "msg_123",
		Model:      "claude-3-5-sonnet-20241022",
		StopReason: "end_turn",
		Usage: anthropic.Usage{
			InputTokens:  100,
			OutputTokens: 50,
		},
		Content: []anthropic.ContentBlock{
			{
				Type: anthropic.ContentBlockTypeText,
				Text: "Hello, user!",
			},
		},
	}

	logger.LogIncomingAPIResponse(response)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Check for required elements
	if !strings.Contains(output, "MESSAGE FROM API: assistant") {
		t.Errorf("Missing 'MESSAGE FROM API: assistant'")
	}
	if !strings.Contains(output, "MESSAGE_ID: msg_123") {
		t.Errorf("Missing message ID")
	}
	if !strings.Contains(output, "MODEL: claude-3-5-sonnet-20241022") {
		t.Errorf("Missing model")
	}
	if !strings.Contains(output, "STOP_REASON: end_turn") {
		t.Errorf("Missing stop reason")
	}
	if !strings.Contains(output, "INPUT_TOKENS: 100") {
		t.Errorf("Missing input tokens")
	}
	if !strings.Contains(output, "OUTPUT_TOKENS: 50") {
		t.Errorf("Missing output tokens")
	}
	if !strings.Contains(output, "[0] TEXT:") {
		t.Errorf("Missing content block")
	}
	if !strings.Contains(output, "Hello, user!") {
		t.Errorf("Missing content text")
	}
}

func TestLogToolUseBlock(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Create a response with tool use
	toolInput := map[string]interface{}{
		"file_path": "/tmp/test.txt",
		"content":   "Hello, world!",
	}
	inputJSON, _ := json.Marshal(toolInput)

	response := &anthropic.Message{
		ID:         "msg_456",
		Model:      "claude-3-5-sonnet-20241022",
		StopReason: "tool_use",
		Usage: anthropic.Usage{
			InputTokens:  150,
			OutputTokens: 75,
		},
		Content: []anthropic.ContentBlock{
			{
				Type:  anthropic.ContentBlockTypeToolUse,
				ID:    "toolu_01A",
				Name:  "write_file",
				Input: inputJSON,
			},
		},
	}

	logger.LogIncomingAPIResponse(response)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Check for tool use elements
	if !strings.Contains(output, "[0] TOOL_USE:") {
		t.Errorf("Missing '[0] TOOL_USE:'")
	}
	if !strings.Contains(output, "NAME: write_file") {
		t.Errorf("Missing tool name")
	}
	if !strings.Contains(output, "ID: toolu_01A") {
		t.Errorf("Missing tool ID")
	}
	if !strings.Contains(output, "INPUT:") {
		t.Errorf("Missing INPUT:")
	}
	// Input should be formatted as key-value, not JSON
	if !strings.Contains(output, "file_path:") {
		t.Errorf("Missing file_path in tool input")
	}
	if !strings.Contains(output, "/tmp/test.txt") {
		t.Errorf("Missing file_path value")
	}
	if !strings.Contains(output, "content:") {
		t.Errorf("Missing content in tool input")
	}
}

func TestLogToolResults(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Create tool results
	results := []anthropic.ContentBlockParamUnion{
		anthropic.NewToolResultBlock(
			"toolu_01A",
			"File written successfully",
			false,
		),
	}

	logger.LogOutgoingToolResults(results)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Check for tool result elements
	if !strings.Contains(output, "MESSAGE TO API: user (tool results)") {
		t.Errorf("Missing 'MESSAGE TO API: user (tool results)'")
	}
	if !strings.Contains(output, "[0] TOOL_RESULT:") {
		t.Errorf("Missing '[0] TOOL_RESULT:'")
	}
	if !strings.Contains(output, "TOOL_USE_ID: toolu_01A") {
		t.Errorf("Missing tool use ID")
	}
	if !strings.Contains(output, "IS_ERROR: false") {
		t.Errorf("Missing IS_ERROR flag")
	}
	if !strings.Contains(output, "File written successfully") {
		t.Errorf("Missing result content")
	}
}

func TestLogToolResultsWithError(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Create tool results with error
	results := []anthropic.ContentBlockParamUnion{
		anthropic.NewToolResultBlock(
			"toolu_01B",
			"Error: file not found",
			true,
		),
	}

	logger.LogOutgoingToolResults(results)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Check for error flag
	if !strings.Contains(output, "IS_ERROR: true") {
		t.Errorf("Expected IS_ERROR: true, got:\n%s", output)
	}
	if !strings.Contains(output, "Error: file not found") {
		t.Errorf("Missing error message")
	}
}

func TestMultipleToolCalls(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Create a response with multiple tool calls
	input1, _ := json.Marshal(map[string]interface{}{"path": "/tmp"})
	input2, _ := json.Marshal(map[string]interface{}{"file_path": "/tmp/test.txt"})

	response := &anthropic.Message{
		ID:         "msg_789",
		Model:      "claude-3-5-sonnet-20241022",
		StopReason: "tool_use",
		Usage: anthropic.Usage{
			InputTokens:  200,
			OutputTokens: 100,
		},
		Content: []anthropic.ContentBlock{
			{
				Type:  anthropic.ContentBlockTypeToolUse,
				ID:    "toolu_01C",
				Name:  "list_files",
				Input: input1,
			},
			{
				Type:  anthropic.ContentBlockTypeToolUse,
				ID:    "toolu_01D",
				Name:  "read_file",
				Input: input2,
			},
		},
	}

	logger.LogIncomingAPIResponse(response)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Both tool calls should be numbered
	if !strings.Contains(output, "[0] TOOL_USE:") {
		t.Errorf("Missing first tool call [0]")
	}
	if !strings.Contains(output, "[1] TOOL_USE:") {
		t.Errorf("Missing second tool call [1]")
	}
	if !strings.Contains(output, "NAME: list_files") {
		t.Errorf("Missing first tool name")
	}
	if !strings.Contains(output, "NAME: read_file") {
		t.Errorf("Missing second tool name")
	}
}

func TestAppendMode(t *testing.T) {
	tmpDir := t.TempDir()

	// Create first logger and write
	logger1, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	logger1.LogOutgoingUserMessage("First message")
	logger1.Close()

	// Create second logger and write
	logger2, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	logger2.LogOutgoingUserMessage("Second message")
	logger2.Close()

	// Read and verify both messages exist
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	if !strings.Contains(output, "First message") {
		t.Errorf("First message not found in appended log")
	}
	if !strings.Contains(output, "Second message") {
		t.Errorf("Second message not found in appended log")
	}
}

func TestFormatComplexToolInput(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger failed: %v", err)
	}
	defer logger.Close()

	// Create complex nested input
	toolInput := map[string]interface{}{
		"file_path": "/tmp/test.txt",
		"options": map[string]interface{}{
			"mode":     "append",
			"encoding": "utf-8",
		},
		"tags": []interface{}{"important", "draft"},
	}
	inputJSON, _ := json.Marshal(toolInput)

	response := &anthropic.Message{
		ID:         "msg_complex",
		Model:      "claude-3-5-sonnet-20241022",
		StopReason: "tool_use",
		Usage: anthropic.Usage{
			InputTokens:  150,
			OutputTokens: 75,
		},
		Content: []anthropic.ContentBlock{
			{
				Type:  anthropic.ContentBlockTypeToolUse,
				ID:    "toolu_complex",
				Name:  "complex_tool",
				Input: inputJSON,
			},
		},
	}

	logger.LogIncomingAPIResponse(response)

	// Read and verify
	content, err := os.ReadFile(tmpDir + "/conversation.log")
	if err != nil {
		t.Fatalf("Failed to read log: %v", err)
	}

	output := string(content)

	// Check nested structure
	if !strings.Contains(output, "file_path:") {
		t.Errorf("Missing file_path")
	}
	if !strings.Contains(output, "options:") {
		t.Errorf("Missing options")
	}
	if !strings.Contains(output, "mode:") {
		t.Errorf("Missing nested mode")
	}
	if !strings.Contains(output, "tags:") {
		t.Errorf("Missing tags array")
	}
}
