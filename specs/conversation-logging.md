# Conversation Logging

## Overview

Logs the exact conversation "wireformat" between the agent and Anthropic API to a separate `conversation.log` file. Unlike `agent.log` (technical/debug logging), this shows the complete message structure in human-readable key-value format for understanding conversation flow and debugging API interactions.

## Key Constraints & Design Decisions

### Log Format

**Human-Readable Key-Value Format (NOT JSON)**
- Each message shows: timestamp, direction (TO API / FROM API), role, and all content blocks
- Content blocks numbered `[0]`, `[1]`, etc. with type labels (TEXT, TOOL_USE, TOOL_RESULT)
- Indentation shows hierarchy (message → content blocks → properties → values)
- Multi-line content is indented to maintain structure

**Complete Message Capture**
- All message metadata: IDs, model, stop_reason, token usage
- All content blocks: text, tool calls, tool results
- Tool parameters shown as nested key-value pairs (not JSON)
- Error status included in tool results (`IS_ERROR: true/false`)

### Architectural Decisions

**Separate Logger Instance**
- Dedicated logger for conversation (separate from agent.log)
- Lives in own module: `internal/agent/conversation_logger/`
- File location: `<working_directory>/conversation.log`
- Appends to file (doesn't overwrite between sessions)

**Logging Points in Message Loop**
1. After adding user message to conversation → Log outgoing message
2. After receiving API response → Log incoming message with all metadata
3. After collecting tool results → Log outgoing tool results

**No Buffering**
- Logs written synchronously (immediately visible for debugging)
- No log rotation (file grows indefinitely)
- No sensitive data redaction (logs everything as-is)

## Usage

### Log Output Format

**User message to API**:
```
[2026-01-14 10:30:45] MESSAGE TO API
ROLE: user
CONTENT:
  [0] TEXT:
    List all markdown files
```

**API response with tool call**:
```
[2026-01-14 10:30:52] MESSAGE FROM API
MESSAGE_ID: msg_01ABC123xyz
MODEL: claude-sonnet-4-5-20250929
ROLE: assistant
STOP_REASON: tool_use
USAGE:
  INPUT_TOKENS: 782
  OUTPUT_TOKENS: 57
CONTENT:
  [0] TEXT:
    I'll list the markdown files.
  [1] TOOL_USE:
    ID: toolu_01ABC
    NAME: list_files
    TYPE: tool_use
    INPUT:
      path: "."
```

**Tool result to API**:
```
[2026-01-14 10:30:52] MESSAGE TO API
ROLE: user
CONTENT:
  [0] TOOL_RESULT:
    TOOL_USE_ID: toolu_01ABC
    IS_ERROR: false
    CONTENT:
      Files in .:
      - README.md (file, 1234 bytes)
```

### Reading the Log

File automatically created at agent startup. View with:
```bash
cat conversation.log
# or tail for live updates
tail -f conversation.log
```

**Common pitfalls**:
- Log file grows unbounded (no rotation) - manually delete/truncate as needed
- No redaction - sensitive data in tool inputs/outputs will be logged
- Timestamps are log write time, not API request/response time

## Testing

**Success Criteria**:
1. conversation.log file created in working directory at startup
2. All user messages logged with timestamp and "MESSAGE TO API"
3. All API responses logged with message ID, model, stop reason, token usage
4. Text content blocks show actual text (not truncated)
5. Tool calls show tool name, ID, and all input parameters
6. Tool results show tool_use_id, error status, and full result content
7. Multi-line content is properly indented
8. Log is append-only (previous session logs preserved)

**Key Test Scenarios**:

```bash
# 1. Basic conversation
> Hello
# Expected: User message and assistant response both logged

# 2. Tool call sequence
> List all files
# Expected:
#   - User message logged
#   - API response with TOOL_USE block logged (shows tool name, ID, input)
#   - Tool result logged (shows tool_use_id, IS_ERROR: false, content)
#   - Final assistant response logged

# 3. Multiple tool calls in one response
> List files and read README.md
# Expected: API response shows multiple TOOL_USE blocks numbered [1], [2]

# 4. Multi-line content
> Create a file with multi-line content
# Expected: Content indented properly in log, readable

# 5. Log persistence
# Stop agent, restart, have another conversation
# Expected: New logs appended (old logs still present)

# 6. Error handling
> Read nonexistent file
# Expected: Tool result logged with IS_ERROR: true and error message
```

**Format Validation Checklist**:
- Every message has timestamp `[YYYY-MM-DD HH:MM:SS]`
- Direction indicator present: "MESSAGE TO API" or "MESSAGE FROM API"
- Content blocks numbered starting from `[0]`
- All properties use uppercase labels (ROLE:, NAME:, INPUT:, etc.)
- Indentation is consistent (2 spaces per level)
