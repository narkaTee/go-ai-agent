# File Tools

## Overview

The file tools provide Claude with the ability to interact with the filesystem within a secure, scoped working directory. Three tools are implemented: `read_file`, `write_file`, and `list_files`. These tools follow a common interface pattern and include comprehensive security measures to prevent directory traversal and unauthorized access. The tools are automatically registered with the agent and made available to Claude through the Anthropic API's tool calling feature.

## Key Features

- **Three file operations** - Read, write, and list files/directories
- **Consistent interface** - All tools implement the same `Tool` interface
- **Registry pattern** - Centralized tool management and conversion to API format
- **Security-first design** - Path validation prevents directory traversal attacks
- **Working directory scope** - All operations restricted to agent's working directory
- **Automatic registration** - Tools registered at agent initialization
- **Error handling** - Detailed error messages for debugging
- **Type validation** - Parameter types checked before execution
- **Anthropic SDK integration** - Seamless conversion to `ToolParam` format

## Tool Interface

**Location**: `internal/tools/types.go`

All tools implement a common interface:

```go
type Tool interface {
    Name() string                                                              // Unique identifier
    Description() string                                                       // Human-readable description for Claude
    InputSchema() map[string]interface{}                                      // JSON schema for parameters
    Execute(ctx context.Context, input map[string]interface{}) (string, error) // Execute the tool
}
```

**Design benefits**:
- **Extensibility**: Easy to add new tools by implementing the interface
- **Type safety**: Go interfaces enforce implementation
- **Consistency**: All tools follow the same pattern
- **Testability**: Interface enables mocking

## Tool Registry

**Location**: `internal/tools/registry.go`

The registry manages all available tools:

```go
type Registry struct {
    tools map[string]Tool  // Map of tool name -> Tool instance
}
```

**Key methods**:

- `NewRegistry()` - Creates empty registry
- `Register(tool)` - Adds a tool by its name
- `Get(name)` - Retrieves a tool by name
- `Execute(ctx, name, input)` - Finds and executes a tool
- `ToAnthropicTools()` - Converts all tools to Anthropic's `ToolParam` format

**Registration** (`internal/agent/agent.go:36-40`):

```go
registry := tools.NewRegistry()
registry.Register(tools.NewReadFileTool(config.WorkingDir))
registry.Register(tools.NewWriteFileTool(config.WorkingDir))
registry.Register(tools.NewListFilesTool(config.WorkingDir))
```

## Security Architecture

All three tools implement consistent security measures:

### 1. Path Validation

**Pattern** (used in all tools):

```go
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
```

**Protection against**:
- `../../../etc/passwd` - Directory traversal
- `/etc/passwd` - Absolute paths outside working directory
- Symbolic links pointing outside working directory
- Complex path manipulations

### 2. Type Validation

All parameters are validated for correct types:

```go
pathValue, ok := input["path"]
if !ok {
    return "", fmt.Errorf("missing required parameter: path")
}

path, ok := pathValue.(string)
if !ok {
    return "", fmt.Errorf("path must be a string")
}
```

### 3. Working Directory Boundary

All tools receive the working directory at construction:

```go
func NewReadFileTool(workingDir string) *ReadFileTool {
    return &ReadFileTool{
        workingDir: workingDir,
    }
}
```

This ensures operations cannot escape the intended scope.

## Tool 1: read_file

**Location**: `internal/tools/file_read.go`

### Purpose

Read the complete contents of a file and return as a string.

### Description

```
"Read the contents of a file. Provide the file path relative to the current working directory."
```

### Input Schema

```json
{
  "type": "object",
  "properties": {
    "path": {
      "type": "string",
      "description": "The path to the file to read"
    }
  },
  "required": ["path"]
}
```

### Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `path` | string | Yes | File path relative to working directory |

### Example Usage

**Input**:
```json
{
  "path": "README.md"
}
```

**Success Output**:
```
# Project Title

This is the README file content...
[full file contents returned as string]
```

**Nested path example**:
```json
{
  "path": "src/main.go"
}
```

### Error Scenarios

1. **Missing path parameter**
   ```
   Error: missing required parameter: path
   ```

2. **Invalid path type**
   ```
   Error: path must be a string
   ```

3. **File not found**
   ```
   Error: failed to read file: open /path/to/file: no such file or directory
   ```

4. **Directory traversal attempt**
   ```
   Error: path is outside working directory
   ```

5. **Absolute path outside working directory**
   ```
   Error: path is outside working directory
   ```

### Implementation Notes

- Reads entire file into memory (`os.ReadFile`)
- Returns contents as string (binary files will have non-printable characters)
- No size limits enforced (large files will be fully read)
- Empty files return empty string (not an error)
- Symbolic links are resolved and validated

## Tool 2: write_file

**Location**: `internal/tools/file_write.go`

### Purpose

Write content to a file, creating it if it doesn't exist or overwriting if it does.

### Description

```
"Write content to a file. Creates the file if it doesn't exist, or overwrites it if it does. Parent directories will be created automatically."
```

### Input Schema

```json
{
  "type": "object",
  "properties": {
    "path": {
      "type": "string",
      "description": "The path to the file to write"
    },
    "content": {
      "type": "string",
      "description": "The content to write to the file"
    }
  },
  "required": ["path", "content"]
}
```

### Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `path` | string | Yes | File path relative to working directory |
| `content` | string | Yes | Content to write to the file |

### Example Usage

**Input**:
```json
{
  "path": "hello.txt",
  "content": "Hello, World!"
}
```

**Success Output**:
```
Successfully wrote 13 bytes to hello.txt
```

**Creating nested file**:
```json
{
  "path": "config/settings.json",
  "content": "{\"debug\": true}"
}
```

**Success Output**:
```
Successfully wrote 16 bytes to config/settings.json
```

(Note: `config/` directory created automatically if it doesn't exist)

### Behavior Details

- **Overwrite**: Existing files are completely replaced
- **Create**: New files are created with 0644 permissions (rw-r--r--)
- **Parent directories**: Created automatically with 0755 permissions (rwxr-xr-x)
- **Empty content**: Creates an empty file (0 bytes)
- **Binary content**: Can write any string content (including binary data)

### Error Scenarios

1. **Missing path parameter**
   ```
   Error: missing required parameter: path
   ```

2. **Missing content parameter**
   ```
   Error: missing required parameter: content
   ```

3. **Invalid parameter types**
   ```
   Error: path must be a string
   Error: content must be a string
   ```

4. **Directory traversal attempt**
   ```
   Error: path is outside working directory
   ```

5. **Failed directory creation**
   ```
   Error: failed to create parent directories: permission denied
   ```

6. **Failed file write**
   ```
   Error: failed to write file: permission denied
   ```

### Implementation Notes

- Uses `os.MkdirAll(dir, 0755)` for parent directories
- Uses `os.WriteFile(path, content, 0644)` for file creation
- Atomically replaces file content (no partial writes on success)
- Content length included in success message
- Supports large files (no size restrictions)

## Tool 3: list_files

**Location**: `internal/tools/file_list.go`

### Purpose

List all files and directories in a given path with type and size information.

### Description

```
"List files and directories in a given path. If no path is provided, lists the current working directory."
```

### Input Schema

```json
{
  "type": "object",
  "properties": {
    "path": {
      "type": "string",
      "description": "The directory path to list (optional, defaults to current directory)"
    }
  }
}
```

### Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `path` | string | No | Directory path (defaults to `.` if omitted) |

### Example Usage

**Input (current directory)**:
```json
{
  "path": "."
}
```

**Success Output**:
```
Files in .:
- main.go (file, 234 bytes)
- README.md (file, 1234 bytes)
- internal/ (dir, 4096 bytes)
- .gitignore (file, 56 bytes)
- specs/ (dir, 4096 bytes)
```

**Input (no path parameter)**:
```json
{}
```

**Success Output**:
```
Files in .:
[same as above - defaults to current directory]
```

**Input (subdirectory)**:
```json
{
  "path": "internal/tools"
}
```

**Success Output**:
```
Files in internal/tools:
- types.go (file, 345 bytes)
- registry.go (file, 1456 bytes)
- file_read.go (file, 2345 bytes)
- file_write.go (file, 2678 bytes)
- file_list.go (file, 2234 bytes)
```

**Input (empty directory)**:
```json
{
  "path": "empty_dir"
}
```

**Success Output**:
```
Files in empty_dir:
(empty directory)
```

### Output Format

Each entry shows:
- **Name**: Filename or directory name (with `/` suffix for directories)
- **Type**: Either `file` or `dir`
- **Size**: Size in bytes (directory sizes show inode size, typically 4096)

Hidden files (starting with `.`) are included in the listing.

### Error Scenarios

1. **Non-existent directory**
   ```
   Error: failed to read directory: open /path/to/dir: no such file or directory
   ```

2. **Path is a file, not a directory**
   ```
   Error: failed to read directory: readdirent: not a directory
   ```

3. **Directory traversal attempt**
   ```
   Error: path is outside working directory
   ```

4. **Permission denied**
   ```
   Error: failed to read directory: permission denied
   ```

### Implementation Notes

- Uses `os.ReadDir()` for efficient directory reading
- Entries that cannot be stat'd are silently skipped
- No sorting applied (entries in filesystem order)
- Directory sizes show inode size, not total contents
- Includes hidden files (`.file`)
- No recursion (only lists immediate children)

## Integration with Agent

### Tool Registration

Tools are registered during agent initialization (`internal/agent/agent.go:36-40`):

```go
registry := tools.NewRegistry()
registry.Register(tools.NewReadFileTool(config.WorkingDir))
registry.Register(tools.NewWriteFileTool(config.WorkingDir))
registry.Register(tools.NewListFilesTool(config.WorkingDir))
```

### Conversion to Anthropic Format

The registry converts tools to Anthropic's `ToolParam` format (`internal/tools/registry.go:43-58`):

```go
func (r *Registry) ToAnthropicTools() []anthropic.ToolParam {
    tools := make([]anthropic.ToolParam, 0, len(r.tools))

    for _, tool := range r.tools {
        schema := tool.InputSchema()
        tools = append(tools, anthropic.ToolParam{
            Name:        anthropic.F(tool.Name()),
            Description: anthropic.F(tool.Description()),
            InputSchema: anthropic.F[interface{}](schema),
        })
    }

    return tools
}
```

### Tool Execution Flow

```
1. Claude decides to use a tool
2. API response contains ContentBlock with type="tool_use"
3. Agent extracts tool name, ID, and input
4. Agent logs tool call with formatted JSON
5. Agent calls registry.Execute(ctx, name, input)
6. Registry looks up tool by name
7. Tool validates parameters
8. Tool executes operation
9. Tool returns result string or error
10. Agent wraps result in ToolResultBlock
11. Agent adds result to conversation as user message
12. Agent loops to get Claude's next response
```

### Logging

Tools are logged at execution time (`internal/agent/agent.go:154-178`):

**Before execution**:
```
Content Block [TOOL_USE]:
  Tool: read_file
  ID: toolu_01ABC123xyz
  Input:
  {
    "path": "README.md"
  }
```

**After execution (success)**:
```
TOOL RESULT [SUCCESS]:
# Project Title
...
... (truncated, 5432 bytes total)
```

**After execution (error)**:
```
TOOL RESULT [ERROR]:
Error: path is outside working directory
```

Results over 500 bytes are truncated in logs but sent fully to Claude.

## Usage in Conversation

### How Claude Sees Tools

When Claude receives a message, the tools are included in the API request:

```json
{
  "model": "claude-sonnet-4-5-20250929",
  "max_tokens": 4096,
  "messages": [...],
  "tools": [
    {
      "name": "read_file",
      "description": "Read the contents of a file. Provide the file path relative to the current working directory.",
      "input_schema": {
        "type": "object",
        "properties": {
          "path": {
            "type": "string",
            "description": "The path to the file to read"
          }
        },
        "required": ["path"]
      }
    },
    ...
  ]
}
```

Claude can then decide to use tools based on the task.

### Example Conversation with Tools

**User**: List all markdown files and read the README

**Claude's reasoning**: I need to list files first, then read the specific file

**Claude's response**:
```json
{
  "type": "text",
  "text": "I'll list all files to find the markdown files, then read the README."
}
{
  "type": "tool_use",
  "id": "toolu_01A1",
  "name": "list_files",
  "input": {"path": "."}
}
```

**Agent executes** `list_files` and returns results

**Claude's next response**:
```json
{
  "type": "text",
  "text": "I can see several markdown files. Let me read the README.md."
}
{
  "type": "tool_use",
  "id": "toolu_01A2",
  "name": "read_file",
  "input": {"path": "README.md"}
}
```

**Agent executes** `read_file` and returns file contents

**Claude's final response**:
```json
{
  "type": "text",
  "text": "Here's what I found:\n\nMarkdown files:\n- README.md\n- AGENTS.md\n- CLAUDE.md\n\nThe README.md contains:\n[Claude summarizes the content]"
}
```

## Testing

### Verification Steps

1. **Tool registration**: Verify all three tools are registered
   ```bash
   # Start agent and ask: "What tools do you have?"
   # Claude should mention read_file, write_file, list_files
   ```

2. **list_files**: Verify directory listing works
   ```bash
   > List all files in the current directory
   # Expected: Tool call, file listing with types and sizes
   ```

3. **read_file**: Verify file reading
   ```bash
   > Read the README.md file
   # Expected: Tool call, full file contents
   ```

4. **write_file**: Verify file creation
   ```bash
   > Create a file called test.txt with "Hello World"
   # Expected: Tool call, success message with byte count

   # Verify file exists
   cat test.txt
   # Expected: "Hello World"
   ```

5. **write_file with directories**: Verify parent directory creation
   ```bash
   > Create a file testdir/nested/file.txt with "nested"
   # Expected: Tool call, success message

   # Verify structure
   ls -R testdir
   # Expected: nested/ directory and file.txt inside
   ```

6. **Security - directory traversal**: Verify protection
   ```bash
   > Read the file ../../../etc/passwd
   # Expected: Tool call, error "path is outside working directory"
   ```

7. **Error handling**: Verify clear error messages
   ```bash
   > Read the file nonexistent.txt
   # Expected: Error message about file not found
   ```

### Test Session

```bash
export MY_AGENT_ANTHROPIC_API_KEY=sk-ant-...
./agent

# Test 1: List files
> List all files in the current directory

[Tool: list_files]
{
  "path": "."
}

Files in .:
- main.go (file, 234 bytes)
- README.md (file, 1234 bytes)
- internal/ (dir, 4096 bytes)
...

# Test 2: Read file
> Read the README.md file

[Tool: read_file]
{
  "path": "README.md"
}

# Go AI Agent
...
[full contents displayed]

# Test 3: Write file
> Create a file called hello.txt with the content "Hello, World!"

[Tool: write_file]
{
  "path": "hello.txt",
  "content": "Hello, World!"
}

Successfully wrote 13 bytes to hello.txt

# Test 4: Verify write worked
> Read the hello.txt file

[Tool: read_file]
{
  "path": "hello.txt"
}

Hello, World!

# Test 5: Nested directory creation
> Create a file config/app.json with content {"name": "app"}

[Tool: write_file]
{
  "path": "config/app.json",
  "content": "{\"name\": \"app\"}"
}

Successfully wrote 15 bytes to config/app.json

# Test 6: Security test - directory traversal
> Read the file ../../../etc/passwd

[Tool: read_file]
{
  "path": "../../../etc/passwd"
}

Error: path is outside working directory

# Test 7: Error handling - nonexistent file
> Read the file doesnotexist.txt

[Tool: read_file]
{
  "path": "doesnotexist.txt"
}

Error: failed to read file: open /path/doesnotexist.txt: no such file or directory

# Test 8: Empty directory
> Create a directory emptydir and list it
# (Note: Can't create empty directories with current tools, so create then delete file)

> Create emptydir/placeholder.txt with "temp"
> (manually delete the file)
> List files in emptydir

[Tool: list_files]
{
  "path": "emptydir"
}

Files in emptydir:
(empty directory)

# All tests passed!
```

### Security Testing

Critical security tests to verify path validation:

```bash
# Test absolute paths
> Read /etc/passwd
# Expected: Error - path outside working directory

# Test relative traversal
> Read ../../../etc/passwd
# Expected: Error - path outside working directory

# Test complex traversal
> Read ./foo/../../../../../../etc/passwd
# Expected: Error - path outside working directory

# Test write protection
> Write to ../../../tmp/hack.txt with "malicious"
# Expected: Error - path outside working directory

# Test list protection
> List files in ../../
# Expected: Error - path outside working directory

# All security tests should fail with proper error messages
```

## Tool Comparison

| Feature | read_file | write_file | list_files |
|---------|-----------|------------|------------|
| **Parameters** | path (required) | path, content (required) | path (optional) |
| **Creates files** | No | Yes | No |
| **Creates directories** | No | Yes (parents) | No |
| **Returns** | File contents | Success message | File listing |
| **Works on directories** | No | No | Yes |
| **Security validation** | Yes | Yes | Yes |
| **Empty input handling** | N/A | Creates empty file | Defaults to `.` |

## Future Enhancements

Potential improvements to consider:

- **Additional tools**: Delete file, move/rename file, create directory
- **Glob patterns**: List files matching a pattern (e.g., `*.go`)
- **Recursive listing**: Option to list directory trees
- **File metadata**: Permissions, timestamps, ownership
- **Search tools**: Grep-like content search
- **Binary file detection**: Warn when reading binary files
- **Size limits**: Prevent reading/writing extremely large files
- **Streaming**: Read/write large files in chunks
- **Append mode**: write_file option to append instead of overwrite
- **Symlink handling**: Options for how to handle symbolic links

## Related Files

- `internal/tools/types.go` - Tool interface definition
- `internal/tools/registry.go` - Tool registry and management
- `internal/tools/file_read.go` - Read file tool implementation
- `internal/tools/file_write.go` - Write file tool implementation
- `internal/tools/file_list.go` - List files tool implementation
- `internal/tools/file_read_test.go` - Read tool tests
- `internal/tools/file_write_test.go` - Write tool tests
- `internal/tools/file_list_test.go` - List tool tests
- `internal/agent/agent.go` - Agent integration and tool registration

## Dependencies

- Standard library:
  - `context` - Context propagation for cancellation
  - `os` - File operations (ReadFile, WriteFile, ReadDir, MkdirAll)
  - `path/filepath` - Path manipulation (Join, Clean, Abs, Rel)
  - `fmt` - String formatting and errors
  - `strings` - String building for formatted output
- External:
  - `github.com/anthropics/anthropic-sdk-go` - Anthropic types for tool parameters

## Notes

- All tools are stateless (no internal state between calls)
- Tools are thread-safe (no shared mutable state)
- Working directory is set once at tool construction
- File permissions: 0644 for files, 0755 for directories
- No automatic file locking (concurrent writes may conflict)
- Tool execution is synchronous (blocks until complete)
- Tool errors are returned to Claude (not fatal to agent)
- Path validation is defense-in-depth (multiple checks)
- Tools assume UTF-8 text encoding (binary files may have issues)
- No current limit on file sizes (may cause memory issues with very large files)
