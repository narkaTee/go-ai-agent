# Base Agent & CLI

## Overview

The base agent is the core of the Go AI Agent system, providing an interactive command-line interface for conversing with Claude. It handles the complete conversation loop, including message management, tool calling, API communication, and logging. The agent uses the Cobra framework for CLI structure and provides a seamless interactive experience where Claude can autonomously use tools to help with coding tasks.

## Key Features

- **Cobra-based CLI** - Professional command-line interface with proper error handling
- **Interactive conversation mode** - Real-time stdin/stdout interaction with Claude
- **Conversation history management** - Maintains full message history across turns
- **Tool calling integration** - Automatic tool execution and result handling
- **API key validation** - Checks for required credentials before starting
- **Working directory scope** - All file operations limited to current directory
- **Comprehensive logging** - All interactions logged to `agent.log` with timestamps
- **Graceful shutdown** - Proper Ctrl+C handling with resource cleanup
- **Context propagation** - Cancellation support throughout the system
- **Styled terminal output** - Color-coded messages using Lipgloss

## Architecture

The agent follows a layered architecture with clear separation of concerns:

```
User Input (stdin)
    ↓
CLI (cmd/root.go) - Cobra command & signal handling
    ↓
Agent Core (internal/agent/agent.go) - Conversation loop & orchestration
    ↓
API Client (internal/api/client.go) - Anthropic SDK wrapper
    ↓
Claude API - Message creation and responses
    ↓
Tool Registry (internal/tools/registry.go) - Tool management
    ↓
Tool Execution - Individual tool implementations
```

## Implementation

### Configuration

**Location**: `internal/agent/config.go`

The agent is configured through a `Config` struct:

### Agent Structure

**Location**: `internal/agent/agent.go`

The Agent struct manages all runtime state:

### CLI Entry Point

**Location**: `cmd/root.go`

The CLI uses Cobra to provide a professional command-line interface

**Initialization flow**:

1. Validate API key from `MY_AGENT_ANTHROPIC_API_KEY` environment variable
2. Create default configuration
3. Get current working directory
4. Create agent instance with configuration
5. Set up context with cancellation for Ctrl+C
6. Register signal handlers (SIGINT, SIGTERM)
7. Run agent in interactive mode
8. Clean up resources on exit

### Conversation Loop

**Location**: `internal/agent/agent.go:70` (`ProcessMessage` method)

The core conversation loop handles multi-turn interactions with tool calling:

```
1. Log and add user message to conversation history
2. Loop:
   a. Check for context cancellation
   b. Call Claude API with conversation + available tools
   c. Log API response (model, tokens, stop reason)
   d. Add assistant response to conversation history
   e. Process each content block:
      - Text block: Display to user via UI
      - Tool use block:
        * Extract tool name and input parameters
        * Execute tool via registry
        * Collect result (success or error)
        * Log execution and result
   f. If no tool use OR stop_reason == "end_turn": break
   g. Otherwise: Add tool results to conversation and continue loop
3. Return control to interactive prompt
```

**Key aspects**:
- **Infinite loop protection**: Stops on `end_turn` or when no tools are used
- **Error handling**: Tool errors returned to Claude for self-correction
- **Context cancellation**: Respects Ctrl+C at every iteration
- **History management**: All messages preserved for context continuity

### Interactive Mode

**Location**: `internal/agent/agent.go:206` (`RunInteractive` method)

Interactive mode provides a continuous conversation experience:

1. Log session start with model and working directory
2. Print welcome message to user
3. Loop:
   - Display `> ` prompt
   - Read user input from stdin (bufio.Scanner)
   - Skip empty lines
   - Process message through conversation loop
   - Display any errors
   - Return to prompt
4. Exit gracefully on EOF (Ctrl+D) or scanner error

### Message Handling

**Location**: `internal/agent/message.go`

Helper functions for creating properly formatted messages:

- `CreateUserMessage(text)` - Creates user text message
- `CreateToolResultMessage(...)` - Creates user message with tool results
- `ExtractToolInput(block)` - Parses JSON tool input from content block

### API Client

**Location**: `internal/api/client.go`

Wrapper around the Anthropic SDK

**Features**:
- Conditional tool inclusion (only sends tools if available)
- Proper context propagation
- Error wrapping with context

### Logging

**Location**: `<working-directory>/agent.log`

The agent logs all activity to a file with timestamps:

**Logged events**:
- Session start (model, working directory)
- User messages (full text)
- API responses (model, stop reason, token counts)
- Content blocks (text and tool use)
- Tool executions (name, ID, input JSON)
- Tool results (success/error, with truncation for large outputs >500 bytes)

**Format example**:
```
================================================================================
[2026-01-14 10:30:45] NEW SESSION STARTED
Model: claude-sonnet-4-5-20250929
Working Directory: /home/user/project
================================================================================

================================================================================
[2026-01-14 10:30:50] USER MESSAGE
List all markdown files

[2026-01-14 10:30:52] API RESPONSE
Model: claude-sonnet-4-5-20250929
Stop Reason: tool_use
Input Tokens: 782, Output Tokens: 57

Content Block [TEXT]:
I'll list all the markdown files in the current directory.

Content Block [TOOL_USE]:
  Tool: list_files
  ID: toolu_01CJgSANfqdF7qakA9Pf1SWn
  Input:
  {
    "path": "."
  }

TOOL RESULT [SUCCESS]:
Files in .:
- README.md (file, 1234 bytes)
- AGENTS.md (file, 567 bytes)
...
```

### Terminal UI

**Location**: `internal/ui/display.go`

Styled output using Charmbracelet Lipgloss:

- `PrintWelcome()` - Blue bold welcome message
- `PrintAssistantMessage(text)` - Cyan bold assistant responses
- `PrintToolExecution(name, input)` - Orange tool execution with JSON
- `PrintError(err)` - Red bold error messages

## Usage

### Setting Up

1. **Set API key**:
   ```bash
   export MY_AGENT_ANTHROPIC_API_KEY=sk-ant-...
   ```

2. **Build the agent**:
   ```bash
   go build -o agent
   ```

3. **Run the agent**:
   ```bash
   ./agent
   ```

### Example Session

```bash
$ export MY_AGENT_ANTHROPIC_API_KEY=sk-ant-api03-...
$ ./agent

Welcome to the AI Coding Agent!
Type your requests and Claude will help you with coding tasks.

> List all markdown files in the current directory

I'll list all the markdown files in the current directory.

[Tool: list_files]
{
  "path": "."
}

Files in .:
- README.md (file, 1234 bytes)
- AGENTS.md (file, 567 bytes)
- CLAUDE.md (file, 890 bytes)

> Read the README.md file

I'll read the README.md file for you.

[Tool: read_file]
{
  "path": "README.md"
}

# Go AI Agent

This is an interactive CLI coding agent...
[file contents displayed]

> Create a file called hello.txt with "Hello World"

I'll create the file for you.

[Tool: write_file]
{
  "path": "hello.txt",
  "content": "Hello World"
}

Successfully wrote 11 bytes to hello.txt

I've created hello.txt with the content "Hello World".

> ^C

Shutting down...
```

### Exiting

- **Ctrl+C** (SIGINT): Graceful shutdown with log file closure
- **Ctrl+D** (EOF): Clean exit from interactive mode
- **SIGTERM**: Graceful shutdown with cleanup

### Viewing Logs

All conversation activity is logged:

```bash
cat agent.log
```

Or follow in real-time:

```bash
tail -f agent.log
```

## Error Handling

The agent handles errors at multiple levels:

1. **API Key Missing**: Validates before agent creation
   ```
   Error: MY_AGENT_ANTHROPIC_API_KEY environment variable is required
   ```

2. **Working Directory**: Checks accessibility at startup
   ```
   Error: failed to get working directory: ...
   ```

3. **Agent Creation**: Validates during initialization
   ```
   Error: failed to create agent: ...
   ```

4. **API Errors**: Wrapped with context during calls
   ```
   Error: API call failed: ...
   ```

5. **Tool Execution Errors**: Returned to Claude for handling
   - Tool errors logged but don't crash the agent
   - Claude receives error message and can retry or adjust approach

## Testing

### Verification Steps

1. **Agent starts successfully**
   ```bash
   ./agent
   ```
   - Should display welcome message
   - Should show `> ` prompt

2. **API key validation**
   ```bash
   unset MY_AGENT_ANTHROPIC_API_KEY
   ./agent
   ```
   - Should error with clear message

3. **Interactive conversation**
   - Type a message and press Enter
   - Should receive response from Claude
   - Should return to prompt

4. **Tool calling**
   - Ask Claude to list files
   - Should see tool execution in orange
   - Should see tool results
   - Should receive Claude's interpretation

5. **Logging**
   ```bash
   cat agent.log
   ```
   - Should contain session info
   - Should log all messages and tool calls

6. **Graceful shutdown**
   - Press Ctrl+C
   - Should print "Shutting down..."
   - Should exit cleanly

### Test Session

```bash
# Set up environment
export MY_AGENT_ANTHROPIC_API_KEY=sk-ant-api03-...

# Test 1: Basic startup
./agent
# Expected: Welcome message and prompt

# Test 2: Simple conversation
> What model are you using?
# Expected: Claude responds with model information

# Test 3: Tool usage
> List all Go files in the current directory
# Expected: Tool execution display, file list, Claude's summary

# Test 4: Multi-turn with tools
> Read the main.go file and explain what it does
# Expected: Tool reads file, Claude explains the code

# Test 5: File creation
> Create a test file called example.txt with "test content"
# Expected: write_file tool execution, success confirmation

# Test 6: Verify log
# (In another terminal)
tail -f agent.log
# Expected: Real-time log of conversation

# Test 7: Graceful exit
# Press Ctrl+C
# Expected: "Shutting down..." message, clean exit

# Test 8: Verify log file closed
ls -la agent.log
# Expected: File exists with recent timestamp
```

## Conversation Flow Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                         User Input                           │
└───────────────────────────┬─────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│              Add to conversation as user message             │
└───────────────────────────┬─────────────────────────────────┘
                            │
                   ┌────────▼─────────┐
                   │  Call Claude API  │
                   │  with conversation│
                   │  + tools          │
                   └────────┬──────────┘
                            │
                            ▼
                ┌───────────────────────┐
                │  Process response      │
                │  content blocks        │
                └───────┬───────────────┘
                        │
           ┌────────────┴─────────────┐
           │                          │
           ▼                          ▼
    ┌──────────┐             ┌────────────┐
    │   Text   │             │  Tool Use  │
    │  Block   │             │   Block    │
    └────┬─────┘             └─────┬──────┘
         │                         │
         ▼                         ▼
  ┌─────────────┐         ┌────────────────┐
  │Display to   │         │ Execute tool   │
  │   user      │         │ Collect result │
  └─────────────┘         └───────┬────────┘
                                  │
                                  ▼
                    ┌──────────────────────────┐
                    │ Add tool results as      │
                    │ user message             │
                    └────────┬─────────────────┘
                             │
                             ▼
                  ┌─────────────────────┐
                  │   Loop again with   │
                  │   tool results      │
                  └──────────┬──────────┘
                             │
                             ▼
                     ┌───────────────┐
                     │  end_turn or  │
                     │  no tools?    │
                     └───┬───────────┘
                         │
                    Yes  │  No
                         │  (continue loop)
                         ▼
                  ┌──────────────┐
                  │Return to     │
                  │ prompt       │
                  └──────────────┘
```

## Signal Handling

The agent properly handles OS signals for graceful shutdown:

**Implementation** (`cmd/root.go:52-61`):

**Handled signals**:
- `SIGINT` (Ctrl+C): Graceful shutdown
- `SIGTERM`: Graceful shutdown (from system/Docker)

**Cleanup actions**:
1. Print shutdown message
2. Close log file
3. Cancel context (propagates to all operations)
4. Exit with code 0

## Related Files

- `main.go` - Entry point that calls CLI Execute()
- `cmd/root.go` - Cobra CLI setup and agent initialization
- `internal/agent/agent.go` - Core agent implementation
- `internal/agent/config.go` - Configuration structure and defaults
- `internal/agent/message.go` - Message creation helpers
- `internal/api/client.go` - Anthropic API client wrapper
- `internal/ui/display.go` - Terminal output styling
- `internal/tools/registry.go` - Tool registry system
- `internal/tools/types.go` - Tool interface definition

## Dependencies

- `github.com/anthropics/anthropic-sdk-go` - Official Anthropic SDK for API calls
- `github.com/spf13/cobra` - CLI framework for professional command-line interface
- `github.com/charmbracelet/lipgloss` - Terminal styling for colored output
- Standard library:
  - `context` - Cancellation and timeout handling
  - `bufio` - Efficient input scanning
  - `os` - File operations and environment variables
  - `os/signal` - Signal handling for graceful shutdown
  - `log` - Structured logging
  - `encoding/json` - JSON parsing for tool inputs

## Notes

- The agent maintains a single conversation thread (no multi-conversation support)
- Log files are appended to (not overwritten) across sessions
- Tool results >500 bytes are truncated in logs but sent fully to Claude
- Context cancellation is checked before each API call
- All file tools are scoped to the working directory for security
- The conversation history grows unbounded (no automatic summarization)
- Empty user input is silently ignored
- Scanner reads one line at a time (no multi-line input support)
