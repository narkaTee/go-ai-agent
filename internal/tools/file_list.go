package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ListFilesTool implements directory listing functionality
type ListFilesTool struct {
	workingDir string
}

// NewListFilesTool creates a new file listing tool
func NewListFilesTool(workingDir string) *ListFilesTool {
	return &ListFilesTool{
		workingDir: workingDir,
	}
}

func (t *ListFilesTool) Name() string {
	return "list_files"
}

func (t *ListFilesTool) Description() string {
	return "List files and directories in a given path. If no path is provided, lists the current working directory."
}

func (t *ListFilesTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "The directory path to list (optional, defaults to current directory)",
			},
		},
	}
}

func (t *ListFilesTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	// Extract path parameter (optional)
	path := "."
	if pathValue, ok := input["path"]; ok {
		if pathStr, ok := pathValue.(string); ok {
			path = pathStr
		}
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
		return "", fmt.Errorf("failed to resolve directory path: %w", err)
	}

	relPath, err := filepath.Rel(absWorkingDir, absPath)
	if err != nil || (len(relPath) > 1 && relPath[0] == '.' && relPath[1] == '.') {
		return "", fmt.Errorf("path is outside working directory")
	}

	// Read directory contents
	entries, err := os.ReadDir(absPath)
	if err != nil {
		return "", fmt.Errorf("failed to read directory: %w", err)
	}

	// Format the output
	var result strings.Builder
	result.WriteString(fmt.Sprintf("Files in %s:\n", path))

	if len(entries) == 0 {
		result.WriteString("(empty directory)")
		return result.String(), nil
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			// Skip entries we can't stat
			continue
		}

		fileType := "file"
		if entry.IsDir() {
			fileType = "dir"
		}

		result.WriteString(fmt.Sprintf("- %s (%s, %d bytes)\n", entry.Name(), fileType, info.Size()))
	}

	return result.String(), nil
}
