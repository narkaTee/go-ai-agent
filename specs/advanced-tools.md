# Advanced Tools

## Overview

Additional tools beyond basic file operations and bash commands. These tools provide specialized functionality for common development tasks.

## Tool Ideas

### 1. Search Files (ripgrep/grep)

Search for patterns across files in the codebase.

**Use Cases:**
- Find all usages of a function
- Search for TODO comments
- Find files containing specific text

**Implementation:**
```go
type SearchFilesTool struct {
	workingDir string
}

// Uses ripgrep or grep to search
// Input: pattern (regex), path (optional), ignore_case (bool)
// Output: Formatted list of matches with file:line:content
```

**Dependencies:** `os/exec` to call `rg` or `grep`

### 2. Git Operations

Specialized git commands as structured tools.

**Tools:**
- `git_status` - Show working tree status
- `git_diff` - Show changes
- `git_log` - Show commit history
- `git_commit` - Create commit
- `git_branch` - Branch operations

**Why not just bash_command?**
- Structured output (parsed, not raw text)
- Better error handling
- Git-specific validation
- Consistent formatting

**Implementation:**
```go
type GitStatusTool struct {
	workingDir string
}

// Parses git status output into structured format
// Returns: Modified files, untracked files, current branch
```

**Dependencies:** `os/exec` + output parsing

### 3. Web Fetch

Fetch content from URLs (API calls, documentation, etc).

**Use Cases:**
- Fetch API documentation
- Read online resources
- Check HTTP endpoints

**Implementation:**
```go
type WebFetchTool struct {
	timeout time.Duration
}

// Input: url (string), method (GET/POST), headers (map)
// Output: Response body (truncated if too large)
```

**Dependencies:** `net/http`

**Safety:** Limit response size, timeout, only HTTP/HTTPS

### 4. File Metadata

Get file information without reading contents.

**Use Cases:**
- Check file size before reading
- Get modification time
- Check if file exists
- List permissions

**Implementation:**
```go
type FileMetadataTool struct {
	workingDir string
}

// Input: path (string)
// Output: Size, mode, modified time, is directory
```

**Dependencies:** `os.Stat`

### 5. JSON/YAML Parser

Parse and query structured data files.

**Use Cases:**
- Read package.json
- Parse configuration files
- Extract specific fields from JSON/YAML

**Implementation:**
```go
type JSONQueryTool struct {
	workingDir string
}

// Input: path (string), query (JSONPath or jq expression)
// Output: Extracted value
```

**Dependencies:** `encoding/json`, `gopkg.in/yaml.v3`, JSON query library

### 6. Code Formatter

Format code files using language-specific formatters.

**Use Cases:**
- Format Go code with gofmt
- Format JavaScript with prettier
- Format Python with black

**Implementation:**
```go
type CodeFormatTool struct {
	workingDir string
}

// Input: path (string), language (optional, auto-detect)
// Runs appropriate formatter (gofmt, prettier, black, etc.)
```

**Dependencies:** `os/exec` to call formatters

### 7. Template Renderer

Render file templates with variables.

**Use Cases:**
- Generate boilerplate code
- Create files from templates
- Fill in configuration files

**Implementation:**
```go
type TemplateRenderTool struct {
	workingDir string
}

// Input: template_path (string), variables (map)
// Output: Rendered content
// Uses Go's text/template
```

**Dependencies:** `text/template`

## Tool Registry Architecture

### Dynamic Tool Loading

Allow tools to be registered dynamically:

```go
// internal/tools/registry.go
func (r *Registry) RegisterAll(tools ...Tool) {
	for _, tool := range tools {
		r.Register(tool)
	}
}

// In agent initialization
registry.RegisterAll(
	NewReadFileTool(workingDir),
	NewWriteFileTool(workingDir),
	NewListFilesTool(workingDir),
	NewBashCommandTool(workingDir),
	NewSearchFilesTool(workingDir),
	NewGitStatusTool(workingDir),
	// ... more tools
)
```

### Conditional Tool Registration

Only register tools if their dependencies are available:

```go
func RegisterAvailableTools(registry *Registry, workingDir string) {
	// Always available
	registry.Register(NewReadFileTool(workingDir))
	registry.Register(NewWriteFileTool(workingDir))
	registry.Register(NewListFilesTool(workingDir))

	// Only if bash is available
	if hasBash() {
		registry.Register(NewBashCommandTool(workingDir))
	}

	// Only if in git repository
	if isGitRepo(workingDir) {
		registry.Register(NewGitStatusTool(workingDir))
		registry.Register(NewGitDiffTool(workingDir))
	}

	// Only if ripgrep is installed
	if hasRipgrep() {
		registry.Register(NewSearchFilesTool(workingDir))
	}
}
```

## Testing Advanced Tools

Each tool should have:
1. **Unit tests**: Test tool logic in isolation
2. **Integration tests**: Test tool with real files/commands
3. **Error tests**: Verify error handling
4. **Edge cases**: Empty input, large output, timeouts

Example test structure:
```go
// internal/tools/search_files_test.go
func TestSearchFilesTool_Execute(t *testing.T) {
	tests := []struct{
		name    string
		pattern string
		want    string
		wantErr bool
	}{
		{"simple search", "TODO", "main.go:15:// TODO: implement", false},
		{"no matches", "NOTFOUND", "", false},
		{"invalid regex", "[", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test implementation
		})
	}
}
```

## Implementation Priority

1. **search_files** - Very useful for code navigation
2. **git_status/git_diff** - Common development workflow
3. **web_fetch** - Helpful for fetching documentation
4. **file_metadata** - Useful, low complexity
5. **json_query** - Helpful for config files
6. **code_format** - Nice to have
7. **template_render** - Specialized use case

## Go Packages Needed

- `os/exec` - External command execution
- `net/http` - Web fetching
- `encoding/json` - JSON parsing
- `gopkg.in/yaml.v3` - YAML parsing
- `text/template` - Template rendering
- `regexp` - Pattern matching

## Trade-offs

**Pros:**
- Specialized tools are more reliable than generic bash commands
- Better error messages and validation
- Structured output
- Easier to test

**Cons:**
- More code to maintain
- Need to keep tools updated
- Duplicates some bash command functionality
- Platform dependencies

## Implementation Effort

**Per tool:** 1-3 hours
**Total (all 7 tools):** 10-15 hours
**Complexity:** Low-Medium per tool
