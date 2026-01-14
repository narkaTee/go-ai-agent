package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileTool_Name(t *testing.T) {
	tool := NewReadFileTool(".")
	if tool.Name() != "read_file" {
		t.Errorf("Expected name 'read_file', got '%s'", tool.Name())
	}
}

func TestReadFileTool_Description(t *testing.T) {
	tool := NewReadFileTool(".")
	desc := tool.Description()
	if desc == "" {
		t.Error("Description should not be empty")
	}
	if !strings.Contains(desc, "Read") {
		t.Error("Description should mention 'Read'")
	}
}

func TestReadFileTool_InputSchema(t *testing.T) {
	tool := NewReadFileTool(".")
	schema := tool.InputSchema()

	// Check schema structure
	if schema["type"] != "object" {
		t.Error("Schema type should be 'object'")
	}

	// Check properties exist
	props, ok := schema["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("Schema should have properties")
	}

	// Check path property exists
	pathProp, ok := props["path"].(map[string]interface{})
	if !ok {
		t.Fatal("Schema should have 'path' property")
	}

	if pathProp["type"] != "string" {
		t.Error("path property should be of type 'string'")
	}

	// Check required fields
	required, ok := schema["required"].([]string)
	if !ok {
		t.Fatal("Schema should have 'required' field")
	}

	hasPath := false
	for _, field := range required {
		if field == "path" {
			hasPath = true
		}
	}
	if !hasPath {
		t.Error("'path' should be in required fields")
	}
}

func TestReadFileTool_Execute_Success(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()

	// Create test file
	testContent := "Hello, World!\nThis is a test file."
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test reading the file
	tool := NewReadFileTool(tmpDir)
	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "test.txt",
	})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result != testContent {
		t.Errorf("Expected content '%s', got '%s'", testContent, result)
	}
}

func TestReadFileTool_Execute_MissingPathParameter(t *testing.T) {
	tool := NewReadFileTool(".")

	// Execute without path parameter
	_, err := tool.Execute(context.Background(), map[string]interface{}{})

	if err == nil {
		t.Error("Expected error for missing 'path' parameter")
	}

	if !strings.Contains(err.Error(), "path") {
		t.Errorf("Error should mention 'path', got: %v", err)
	}
}

func TestReadFileTool_Execute_InvalidPathType(t *testing.T) {
	tool := NewReadFileTool(".")

	// Execute with non-string path
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": 123, // integer instead of string
	})

	if err == nil {
		t.Error("Expected error for non-string path parameter")
	}

	if !strings.Contains(err.Error(), "string") {
		t.Errorf("Error should mention 'string', got: %v", err)
	}
}

func TestReadFileTool_Execute_FileNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewReadFileTool(tmpDir)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "nonexistent.txt",
	})

	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestReadFileTool_Execute_DirectoryTraversalPrevention(t *testing.T) {
	tmpDir := t.TempDir()

	// Create file outside working directory
	outsideFile := filepath.Join(os.TempDir(), "outside.txt")
	os.WriteFile(outsideFile, []byte("secret"), 0644)
	defer os.Remove(outsideFile)

	tool := NewReadFileTool(tmpDir)

	// Try to read file outside working directory
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "../../" + filepath.Base(outsideFile),
	})

	if err == nil {
		t.Error("Expected error for directory traversal attempt")
	}

	if !strings.Contains(err.Error(), "outside") {
		t.Errorf("Error should mention path is outside working directory, got: %v", err)
	}
}

func TestReadFileTool_Execute_AbsolutePath(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("test"), 0644)

	tool := NewReadFileTool(tmpDir)

	// Try to read with absolute path (should still validate it's within working dir)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": testFile,
	})

	// Should work if absolute path is within working directory
	if err != nil {
		t.Logf("Absolute path within working dir: %v", err)
	}
}

func TestReadFileTool_Execute_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create empty file
	testFile := filepath.Join(tmpDir, "empty.txt")
	os.WriteFile(testFile, []byte(""), 0644)

	tool := NewReadFileTool(tmpDir)
	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "empty.txt",
	})

	if err != nil {
		t.Fatalf("Should handle empty files: %v", err)
	}

	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}
}
