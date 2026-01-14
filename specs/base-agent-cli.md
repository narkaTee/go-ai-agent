# Base Agent & CLI

## Overview

Interactive CLI for conversing with Claude using the Anthropic API. The agent maintains conversation history, executes tools autonomously, and provides a seamless terminal experience for AI-assisted coding tasks using the Cobra framework.

## Key Constraints & Design Decisions

**Architecture**:
- Layered architecture: CLI (Cobra) → Agent Core → API Client → Claude API → Tool Registry
- Single conversation thread per session (no multi-conversation support)
- Conversation history grows unbounded throughout session (known limitation - no automatic summarization)

**Security**:
- All file operations MUST be scoped to the working directory only
- API key MUST be validated before agent initialization
- No file operations permitted outside working directory boundary

**Error Handling**:
- Tool execution errors are returned to Claude for self-correction (agent continues)
- Agent MUST NOT crash on tool failures
- API errors should be wrapped with context for debugging

**Cancellation & Shutdown**:
- Context cancellation MUST be checked before each API call in the conversation loop
- Graceful shutdown required: handle SIGINT (Ctrl+C) and SIGTERM
- Cleanup actions on exit: close log files, cancel context, clean resource release

**Logging**:
- All messages and tool calls logged to `agent.log` with timestamps
- Log files append across sessions (manual cleanup required)
- Tool results >500 bytes truncated in logs only (full results sent to Claude)

**User Experience**:
- Empty input silently ignored (no error)
- Ctrl+D (EOF) provides clean exit
- Styled terminal output using color-coded messages (Lipgloss)
- Tool execution prevents infinite loops: stops on `end_turn` or when no tools called

## Configuration

**Required Environment Variables**:
- `MY_AGENT_ANTHROPIC_API_KEY` - Anthropic API key for authentication

**Dependencies**:
- `github.com/anthropics/anthropic-sdk-go` - Official Anthropic SDK
- `github.com/spf13/cobra` - CLI framework
- `github.com/charmbracelet/lipgloss` - Terminal styling

## Usage

### Starting the Agent

```bash
export MY_AGENT_ANTHROPIC_API_KEY=sk-ant-...
go build -o agent
./agent
```

### Example Interaction

```
Welcome to the AI Coding Agent!

> List all markdown files in the current directory

I'll list all the markdown files...

[Tool: list_files]
{
  "path": "."
}

Files in .:
- README.md (file, 1234 bytes)
- CLAUDE.md (file, 890 bytes)

> Read the README.md file
[Tool reads and displays file contents]

> ^C
Shutting down...
```

### Exit Options

- **Ctrl+C** (SIGINT): Graceful shutdown with cleanup
- **Ctrl+D** (EOF): Clean exit from interactive mode
- **SIGTERM**: Graceful shutdown (from system/Docker)

## Testing

**Success Criteria**:
1. Agent starts successfully with valid API key
2. Agent fails clearly and immediately without valid API key
3. Interactive prompt accepts input and returns Claude responses
4. Tool calls execute automatically and results flow back to Claude
5. Tool execution errors don't crash the agent (Claude receives error message)
6. All conversation activity logged to `agent.log`
7. Ctrl+C triggers graceful shutdown with resource cleanup
8. Context cancellation prevents hung operations

**Key Test Scenarios**:

1. **Missing API key**:
   ```bash
   unset MY_AGENT_ANTHROPIC_API_KEY
   ./agent
   ```
   Expected: Clear error message about missing environment variable

2. **Basic conversation**:
   - Type: "What model are you using?"
   - Expected: Claude responds, returns to prompt

3. **Tool execution**:
   - Type: "List all Go files"
   - Expected: Tool executes, displays results, Claude summarizes

4. **Tool error handling**:
   - Type: "Read /etc/passwd" (outside working directory)
   - Expected: Tool returns error, Claude reports it, agent continues

5. **Logging verification**:
   ```bash
   cat agent.log
   ```
   Expected: Contains session start, messages, tool calls, timestamps

6. **Graceful shutdown**:
   - Press Ctrl+C during operation
   - Expected: Prints "Shutting down...", exits cleanly, log file closed
