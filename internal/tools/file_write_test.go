package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFileTool_Name(t *testing.T) {
	tool := NewWriteFileTool(".")
	if tool.Name() != "write_file" {
		t.Errorf("Expected name 'write_file', got '%s'", tool.Name())
	}
}

func TestWriteFileTool_Description(t *testing.T) {
	tool := NewWriteFileTool(".")
	desc := tool.Description()
	if desc == "" {
		t.Error("Description should not be empty")
	}
	if !strings.Contains(desc, "Write") || !strings.Contains(desc, "write") {
		t.Error("Description should mention 'Write' or 'write'")
	}
}

func TestWriteFileTool_InputSchema(t *testing.T) {
	tool := NewWriteFileTool(".")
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

	// Check path property
	pathProp, ok := props["path"].(map[string]interface{})
	if !ok {
		t.Fatal("Schema should have 'path' property")
	}
	if pathProp["type"] != "string" {
		t.Error("path property should be of type 'string'")
	}

	// Check content property
	contentProp, ok := props["content"].(map[string]interface{})
	if !ok {
		t.Fatal("Schema should have 'content' property")
	}
	if contentProp["type"] != "string" {
		t.Error("content property should be of type 'string'")
	}

	// Check required fields
	required, ok := schema["required"].([]string)
	if !ok {
		t.Fatal("Schema should have 'required' field")
	}

	hasPath := false
	hasContent := false
	for _, field := range required {
		if field == "path" {
			hasPath = true
		}
		if field == "content" {
			hasContent = true
		}
	}
	if !hasPath {
		t.Error("'path' should be in required fields")
	}
	if !hasContent {
		t.Error("'content' should be in required fields")
	}
}

func TestWriteFileTool_Execute_Success(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewWriteFileTool(tmpDir)

	testContent := "Hello, World!\nThis is a test."
	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "test.txt",
		"content": testContent,
	})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !strings.Contains(result, "Success") {
		t.Errorf("Result should indicate success, got: %s", result)
	}

	// Verify file was written
	written, err := os.ReadFile(filepath.Join(tmpDir, "test.txt"))
	if err != nil {
		t.Fatalf("Failed to read written file: %v", err)
	}

	if string(written) != testContent {
		t.Errorf("Expected content '%s', got '%s'", testContent, string(written))
	}
}

func TestWriteFileTool_Execute_Overwrite(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	// Create initial file
	os.WriteFile(testFile, []byte("original content"), 0644)

	tool := NewWriteFileTool(tmpDir)

	// Overwrite
	newContent := "new content"
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "test.txt",
		"content": newContent,
	})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Verify overwrite
	written, _ := os.ReadFile(testFile)
	if string(written) != newContent {
		t.Errorf("Expected content '%s', got '%s'", newContent, string(written))
	}
}

func TestWriteFileTool_Execute_CreateParentDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewWriteFileTool(tmpDir)

	// Write to nested path
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "subdir1/subdir2/test.txt",
		"content": "nested file",
	})

	if err != nil {
		t.Fatalf("Should create parent directories: %v", err)
	}

	// Verify file exists
	testFile := filepath.Join(tmpDir, "subdir1", "subdir2", "test.txt")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("File should exist in nested directory")
	}
}

func TestWriteFileTool_Execute_MissingPathParameter(t *testing.T) {
	tool := NewWriteFileTool(".")

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"content": "test",
	})

	if err == nil {
		t.Error("Expected error for missing 'path' parameter")
	}

	if !strings.Contains(err.Error(), "path") {
		t.Errorf("Error should mention 'path', got: %v", err)
	}
}

func TestWriteFileTool_Execute_MissingContentParameter(t *testing.T) {
	tool := NewWriteFileTool(".")

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "test.txt",
	})

	if err == nil {
		t.Error("Expected error for missing 'content' parameter")
	}

	if !strings.Contains(err.Error(), "content") {
		t.Errorf("Error should mention 'content', got: %v", err)
	}
}

func TestWriteFileTool_Execute_InvalidPathType(t *testing.T) {
	tool := NewWriteFileTool(".")

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    123, // integer instead of string
		"content": "test",
	})

	if err == nil {
		t.Error("Expected error for non-string path parameter")
	}

	if !strings.Contains(err.Error(), "string") {
		t.Errorf("Error should mention 'string', got: %v", err)
	}
}

func TestWriteFileTool_Execute_InvalidContentType(t *testing.T) {
	tool := NewWriteFileTool(".")

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "test.txt",
		"content": 123, // integer instead of string
	})

	if err == nil {
		t.Error("Expected error for non-string content parameter")
	}

	if !strings.Contains(err.Error(), "string") {
		t.Errorf("Error should mention 'string', got: %v", err)
	}
}

func TestWriteFileTool_Execute_DirectoryTraversalPrevention(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewWriteFileTool(tmpDir)

	// Try to write outside working directory
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "../../outside.txt",
		"content": "malicious",
	})

	if err == nil {
		t.Error("Expected error for directory traversal attempt")
	}

	if !strings.Contains(err.Error(), "outside") {
		t.Errorf("Error should mention path is outside working directory, got: %v", err)
	}
}

func TestWriteFileTool_Execute_EmptyContent(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewWriteFileTool(tmpDir)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "empty.txt",
		"content": "",
	})

	if err != nil {
		t.Fatalf("Should allow empty content: %v", err)
	}

	// Verify empty file was created
	content, _ := os.ReadFile(filepath.Join(tmpDir, "empty.txt"))
	if len(content) != 0 {
		t.Error("File should be empty")
	}
}

func TestWriteFileTool_Execute_LargeContent(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewWriteFileTool(tmpDir)

	// Create large content (1MB)
	largeContent := strings.Repeat("test\n", 200000)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path":    "large.txt",
		"content": largeContent,
	})

	if err != nil {
		t.Fatalf("Should handle large files: %v", err)
	}

	// Verify size
	info, _ := os.Stat(filepath.Join(tmpDir, "large.txt"))
	if info.Size() != int64(len(largeContent)) {
		t.Errorf("Expected size %d, got %d", len(largeContent), info.Size())
	}
}
