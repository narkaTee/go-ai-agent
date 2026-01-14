package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListFilesTool_Name(t *testing.T) {
	tool := NewListFilesTool(".")
	if tool.Name() != "list_files" {
		t.Errorf("Expected name 'list_files', got '%s'", tool.Name())
	}
}

func TestListFilesTool_Description(t *testing.T) {
	tool := NewListFilesTool(".")
	desc := tool.Description()
	if desc == "" {
		t.Error("Description should not be empty")
	}
	if !strings.Contains(desc, "List") && !strings.Contains(desc, "list") {
		t.Error("Description should mention 'List' or 'list'")
	}
}

func TestListFilesTool_InputSchema(t *testing.T) {
	tool := NewListFilesTool(".")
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

	// Check path property (optional)
	pathProp, ok := props["path"].(map[string]interface{})
	if !ok {
		t.Fatal("Schema should have 'path' property")
	}
	if pathProp["type"] != "string" {
		t.Error("path property should be of type 'string'")
	}

	// Note: path is optional, so should NOT be in required fields
	// or required field may not exist
	if required, ok := schema["required"].([]string); ok {
		for _, field := range required {
			if field == "path" {
				t.Error("'path' should be optional (not in required fields)")
			}
		}
	}
}

func TestListFilesTool_Execute_CurrentDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	os.WriteFile(filepath.Join(tmpDir, "file1.txt"), []byte("test"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "file2.md"), []byte("test"), 0644)
	os.Mkdir(filepath.Join(tmpDir, "subdir"), 0755)

	tool := NewListFilesTool(tmpDir)

	// List with empty path (should default to current dir)
	result, err := tool.Execute(context.Background(), map[string]interface{}{})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should contain all files
	if !strings.Contains(result, "file1.txt") {
		t.Error("Result should contain 'file1.txt'")
	}
	if !strings.Contains(result, "file2.md") {
		t.Error("Result should contain 'file2.md'")
	}
	if !strings.Contains(result, "subdir") {
		t.Error("Result should contain 'subdir'")
	}
}

func TestListFilesTool_Execute_SpecificPath(t *testing.T) {
	tmpDir := t.TempDir()

	// Create subdirectory with files
	subdir := filepath.Join(tmpDir, "subdir")
	os.Mkdir(subdir, 0755)
	os.WriteFile(filepath.Join(subdir, "nested.txt"), []byte("test"), 0644)

	tool := NewListFilesTool(tmpDir)

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "subdir",
	})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !strings.Contains(result, "nested.txt") {
		t.Error("Result should contain 'nested.txt'")
	}
}

func TestListFilesTool_Execute_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	emptyDir := filepath.Join(tmpDir, "empty")
	os.Mkdir(emptyDir, 0755)

	tool := NewListFilesTool(tmpDir)

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "empty",
	})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !strings.Contains(result, "empty") {
		t.Error("Result should mention empty directory")
	}
}

func TestListFilesTool_Execute_NonexistentDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewListFilesTool(tmpDir)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "nonexistent",
	})

	if err == nil {
		t.Error("Expected error for non-existent directory")
	}
}

func TestListFilesTool_Execute_DirectoryTraversalPrevention(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewListFilesTool(tmpDir)

	// Try to list outside working directory
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "../../",
	})

	if err == nil {
		t.Error("Expected error for directory traversal attempt")
	}

	if !strings.Contains(err.Error(), "outside") {
		t.Errorf("Error should mention path is outside working directory, got: %v", err)
	}
}

func TestListFilesTool_Execute_FileInsteadOfDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(testFile, []byte("test"), 0644)

	tool := NewListFilesTool(tmpDir)

	// Try to list a file instead of directory
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": "file.txt",
	})

	if err == nil {
		t.Error("Expected error when trying to list a file")
	}
}

func TestListFilesTool_Execute_ShowsFileTypes(t *testing.T) {
	tmpDir := t.TempDir()

	// Create file and directory
	os.WriteFile(filepath.Join(tmpDir, "file.txt"), []byte("test"), 0644)
	os.Mkdir(filepath.Join(tmpDir, "dir"), 0755)

	tool := NewListFilesTool(tmpDir)
	result, err := tool.Execute(context.Background(), map[string]interface{}{})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should indicate file types
	if !strings.Contains(result, "file") && !strings.Contains(result, "dir") {
		t.Error("Result should indicate file types (file/dir)")
	}
}

func TestListFilesTool_Execute_ShowsFileSizes(t *testing.T) {
	tmpDir := t.TempDir()

	// Create file with known size
	testContent := "test content"
	os.WriteFile(filepath.Join(tmpDir, "file.txt"), []byte(testContent), 0644)

	tool := NewListFilesTool(tmpDir)
	result, err := tool.Execute(context.Background(), map[string]interface{}{})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should show size in bytes
	if !strings.Contains(result, "bytes") {
		t.Error("Result should show file sizes in bytes")
	}
}

func TestListFilesTool_Execute_InvalidPathType(t *testing.T) {
	tool := NewListFilesTool(".")

	// Path parameter should be optional, but if provided must be string
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": 123, // integer instead of string
	})

	// Tool should handle this gracefully (either error or treat as empty)
	// If it errors, check the error message
	if err != nil && !strings.Contains(err.Error(), "string") && !strings.Contains(err.Error(), "type") {
		t.Errorf("If error occurs for invalid type, should mention type issue, got: %v", err)
	}
}

func TestListFilesTool_Execute_DotPath(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte("test"), 0644)

	tool := NewListFilesTool(tmpDir)

	// Explicitly specify current directory
	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"path": ".",
	})

	if err != nil {
		t.Fatalf("Execute failed for '.' path: %v", err)
	}

	if !strings.Contains(result, "test.txt") {
		t.Error("Should list files when path is '.'")
	}
}

func TestListFilesTool_Execute_HiddenFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create hidden file (starts with .)
	os.WriteFile(filepath.Join(tmpDir, ".hidden"), []byte("test"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("test"), 0644)

	tool := NewListFilesTool(tmpDir)
	result, err := tool.Execute(context.Background(), map[string]interface{}{})

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should show hidden files
	if !strings.Contains(result, ".hidden") {
		t.Error("Should list hidden files (starting with .)")
	}
	if !strings.Contains(result, "visible.txt") {
		t.Error("Should list visible files")
	}
}
