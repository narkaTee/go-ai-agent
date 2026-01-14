# Bash Command Execution

## Overview

Add a tool that allows the agent to execute bash commands. This dramatically expands the agent's capabilities, enabling it to run build tools, git operations, package managers, and any other CLI tools.

## Use Cases

- **Build automation**: Run `npm install`, `go build`, `make`, etc.
- **Git operations**: Commit changes, create branches, push to remote
- **Testing**: Run test suites and analyze results
- **Package management**: Install dependencies, update packages
- **System inspection**: Check disk space, list processes, examine logs

## Implementation Approach

### Safety Considerations

**CRITICAL**: Command execution is powerful but risky. Implement safeguards:

1. **Working directory restriction**: Commands run in agent's working directory
2. **Timeout**: Set reasonable timeout (default 30s, configurable)
3. **Output limits**: Cap output size to prevent memory issues
4. **Dangerous command detection**: Warn or block destructive commands (rm -rf, dd, etc.)
5. **Environment sanitization**: Control which environment variables are passed

### Changes Required

1. **New tool** (`internal/tools/bash_command.go`):
   - Execute commands via `os/exec`
   - Capture stdout and stderr
   - Handle timeouts
   - Return combined output

2. **Agent Core** (`internal/agent/agent.go`):
   - Register bash command tool
   - Optional: Add confirmation mode for dangerous commands

## Testing

1. **Simple command**: Execute `echo "hello"`, verify output
2. **Command with output**: Run `ls -la`, verify directory listing
3. **Error handling**: Execute invalid command, verify error
4. **Timeout**: Run `sleep 60` with 5s timeout, verify cancellation
5. **Dangerous command**: Try `rm -rf /`, verify blocked
6. **Working directory**: Verify commands run in correct directory
7. **Large output**: Command with lots of output, verify truncation

## Example Usage

```bash
> Run npm install to install the dependencies

[Tool: bash_command] {"command": "npm install"}

npm WARN deprecated xyz@1.0.0: This package is deprecated

added 245 packages, and audited 246 packages in 3s

I've successfully installed all npm dependencies.

> Create a new git branch called feature/add-auth

[Tool: bash_command] {"command": "git checkout -b feature/add-auth"}

Switched to a new branch 'feature/add-auth'

The branch has been created and checked out.
```

## Advanced Features

### Command Confirmation Mode

Add optional confirmation before executing commands:

```go
type BashCommandTool struct {
	workingDir      string
	timeout         time.Duration
	requireConfirm  bool  // Ask user before executing
}

// In agent, before executing:
if tool.RequiresConfirmation() {
	fmt.Printf("Execute: %s? [y/N] ", command)
	// Wait for user input
}
```

### Command History

Track all executed commands for audit/debugging:

```go
type CommandHistory struct {
	Command   string
	Output    string
	Error     error
	Timestamp time.Time
}

func (t *BashCommandTool) GetHistory() []CommandHistory {
	return t.history
}
```

## Security Best Practices

1. **Never run as root**: Agent should run with user permissions
2. **Timeout all commands**: Prevent infinite loops
3. **Sanitize input**: Be careful with command injection
4. **Limit output**: Prevent DoS via massive output
5. **Audit logging**: Log all executed commands
6. **Command whitelist**: Optional allow-only mode for production

## Trade-offs

**Pros:**
- Massively expands agent capabilities
- Can automate build/test/deploy workflows
- Enables git integration
- No need for separate tools for common operations

**Cons:**
- Security risk if not careful
- Commands can have side effects
- Harder to make agent behavior deterministic
- Platform-specific (bash may not be available everywhere)

## Implementation Effort

**Estimated:** 2-3 hours
**Complexity:** Medium (safety considerations)
**Files to create:** 1 (bash_command.go)
**Files to modify:** 1 (agent.go - register tool)
