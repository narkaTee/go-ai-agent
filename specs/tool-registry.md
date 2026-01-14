# Tool Registry

## Overview

The tool registry provides a centralized mechanism for managing, registering, and executing tools that Claude can call. It maintains a map of available tools, converts them to Anthropic's API format, and routes tool execution requests to the appropriate tool implementation. All tools must implement a common `Tool` interface to be registered.

## Key Constraints & Design Decisions

### Tool Interface Contract

**CRITICAL: All tools MUST implement the `Tool` interface**

[Interface code](../internal/tools/types.go)

Instead of referencing this document other specs **MUST** just reference the interface code file directly.

### Architectural Decisions

**Registry is a Simple Map**
- Tools stored in `map[string]Tool` indexed by name
- No complex lifecycle management - tools are registered once at startup
- Thread-safe for concurrent reads (no writes after initialization)

**Conversion to Anthropic Format**
- Registry provides `ToAnthropicTools()` method that converts all registered tools to `[]anthropic.ToolParam`
- This conversion happens once per API request
- Each tool's `Name()`, `Description()`, and `InputSchema()` are packaged for the API

**Error Handling**
- Tool not found: Returns error from `Execute()` method
- Tool execution errors: Returned as-is (not fatal to agent)
- No tool validation at registration time (assumes tools are correct)

## Usage

### Registering Tools

```go
registry := tools.NewRegistry()
registry.Register(tools.NewReadFileTool(workingDir))
registry.Register(tools.NewWriteFileTool(workingDir))
registry.Register(tools.NewListFilesTool(workingDir))
```

Tools are registered at agent initialization, before the conversation loop starts.

### Executing Tools

```go
result, err := registry.Execute(ctx, toolName, inputParams)
if err != nil {
    // Handle error - tool not found or execution failed
}
// result is a string to send back to Claude
```

The agent calls this when Claude returns a `tool_use` content block. The registry looks up the tool by name and delegates to its `Execute()` method.

### Converting for API

```go
anthropicTools := registry.ToAnthropicTools()
// Pass to API client in request
```

The agent calls this before making each API request to include tool definitions.

## Testing

**Success Criteria**:
1. Tools can be registered and retrieved by name
2. Attempting to execute a non-existent tool returns clear error
3. Tool execution delegates correctly to the tool's `Execute()` method
4. Conversion to Anthropic format includes all registered tools with correct schema
5. Multiple tools with same name: last registration wins (no error)

**Key Test Scenarios**:

```go
# 1. Register and retrieve
registry.Register(mockTool)
tool := registry.Get("mock_tool")
# Expected: Returns the registered tool

# 2. Execute registered tool
result, err := registry.Execute(ctx, "mock_tool", input)
# Expected: Delegates to mockTool.Execute()

# 3. Execute non-existent tool
result, err := registry.Execute(ctx, "nonexistent", input)
# Expected: Error "tool not found: nonexistent"

# 4. Convert to Anthropic format
tools := registry.ToAnthropicTools()
# Expected: Array of ToolParam with name, description, input_schema

# 5. Duplicate registration
registry.Register(tool1WithName("duplicate"))
registry.Register(tool2WithName("duplicate"))
# Expected: Second registration overwrites first
```

**Common pitfalls**:
- Registering tools with duplicate names silently overwrites
- No validation that InputSchema is valid JSON Schema
- Tools registered after conversation starts won't be available until next conversation
