package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// ReadFileTool implements file reading functionality
type ReadFileTool struct {
	workingDir string
}

// NewReadFileTool creates a new file reading tool
func NewReadFileTool(workingDir string) *ReadFileTool {
	return &ReadFileTool{
		workingDir: workingDir,
	}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return "Read the contents of a file. Provide the file path relative to the current working directory."
}

func (t *ReadFileTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "The path to the file to read",
			},
		},
		"required": []string{"path"},
	}
}

func (t *ReadFileTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	// Extract and validate path parameter
	pathValue, ok := input["path"]
	if !ok {
		return "", fmt.Errorf("missing required parameter: path")
	}

	path, ok := pathValue.(string)
	if !ok {
		return "", fmt.Errorf("path must be a string")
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

	// Read the file
	content, err := os.ReadFile(absPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	return string(content), nil
}
