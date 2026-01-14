package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// WriteFileTool implements file writing functionality
type WriteFileTool struct {
	workingDir string
}

// NewWriteFileTool creates a new file writing tool
func NewWriteFileTool(workingDir string) *WriteFileTool {
	return &WriteFileTool{
		workingDir: workingDir,
	}
}

func (t *WriteFileTool) Name() string {
	return "write_file"
}

func (t *WriteFileTool) Description() string {
	return "Write content to a file. Creates the file if it doesn't exist, or overwrites it if it does. Parent directories will be created automatically."
}

func (t *WriteFileTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "The path to the file to write",
			},
			"content": map[string]interface{}{
				"type":        "string",
				"description": "The content to write to the file",
			},
		},
		"required": []string{"path", "content"},
	}
}

func (t *WriteFileTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	// Extract and validate path parameter
	pathValue, ok := input["path"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: path")
	}

	path, ok := pathValue.(string)
	if !ok {
		return "", fmt.Errorf("path must be a string")
	}

	// Extract and validate content parameter
	contentValue, ok := input["content"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: content")
	}

	content, ok := contentValue.(string)
	if !ok {
		return "", fmt.Errorf("content must be a string")
	}

	// Resolve path relative to working directory
	fullPath := filepath.Join(t.workingDir, path)

	// Clean the path to prevent directory traversal attacks
	fullPath = filepath.Clean(fullPath)

	// Verify the path is still within the working directory
	absWorkingDir, err := filepath.Abs(t.workingDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve working directory: %w", err)
	}

	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve file path: %w", err)
	}

	relPath, err := filepath.Rel(absWorkingDir, absPath)
	if err != nil || (len(relPath) > 1 && relPath[0] == '.' && relPath[1] == '.') {
		return "", fmt.Errorf("path is outside working directory")
	}

	// Create parent directories if they don't exist
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create parent directories: %w", err)
	}

	// Write the file
	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), nil
}
