# Go AI Agent

A command-line AI coding agent powered by Anthropic's Claude, built in Go. The agent can autonomously read, write, and list files to help with coding tasks through natural conversation.

## Why?

To Lean about agents and experiment with non-bloated spec driven development!

## Features

- **Interactive Conversation Mode**: Chat naturally with the agent
- **File Operations**: Read, write, and list files automatically
- **Automatic Tool Execution**: Agent executes tools without confirmation
- **Colored Terminal Output**: Easy-to-read formatted responses
- **Type-Safe**: Built with Go's strong type system
- **Single Binary**: Compile once, run anywhere

## Installation

### Prerequisites

- Go 1.22 or higher
- Anthropic API key ([Get one here](https://console.anthropic.com/))

### From Source

```bash
# Clone the repository
git clone https://github.com/narkaTee/go-ai-agent.git
cd go-ai-agent

# Build the binary
go build -o agent .

# Or use make
make build
```

### Cross-Compilation

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o agent-linux .

# macOS
GOOS=darwin GOARCH=amd64 go build -o agent-macos .

# Windows
GOOS=windows GOARCH=amd64 go build -o agent.exe .
```

## Quick Start

1. Set your Anthropic API key:
```bash
export MY_AGENT_ANTHROPIC_API_KEY=sk-ant-...
```

2. Run the agent:
```bash
./agent
```

3. Start chatting!

## Available Tools

The agent has access to these file operation tools:

- **read_file** - Read contents of a file
- **write_file** - Write or overwrite a file
- **list_files** - List files in a directory

## Project Structure

```
go-ai-agent/
├── cmd/              # CLI commands (Cobra)
├── internal/
│   ├── agent/        # Core agent logic
│   ├── api/          # Anthropic API client
│   ├── tools/        # Tool implementations
│   └── ui/           # Display formatting
├── specs/            # Future feature specifications
├── main.go           # Entry point
└── go.mod            # Dependencies
```

## Future Enhancements

See the [specs/](./specs/) directory for detailed specifications of planned features:

- Bash command execution
- Streaming responses
- Conversation persistence
- Advanced tools (git, search, web fetch)
- Terminal UI (TUI) mode
- Safety features (confirmation, dry-run)
- Configuration files
- Metrics & logging

## Development

### Running in Development

```bash
go run .
```

### Running Tests

```bash
go test ./...
```

### Code Structure

The project follows standard Go project layout:

- `cmd/` - Command-line interface
- `internal/` - Private application code
  - `agent/` - Agent core logic and conversation loop
  - `api/` - Anthropic SDK wrapper
  - `tools/` - Tool interface and implementations
  - `ui/` - Terminal display and formatting

## Architecture

The agent follows a simple loop architecture:

1. User provides input
2. Agent sends message + available tools to Claude API
3. Claude responds with text and/or tool calls
4. Agent executes requested tools
5. Agent sends tool results back to Claude
6. Loop continues until Claude provides final response

See [AGENTS.md](./AGENTS.md) for detailed documentation.

## Inspiration

This project was inspired by:
- [https://ghuntley.com/agent/](https://ghuntley.com/agent/)
- [https://ampcode.com/how-to-build-an-agent](https://ampcode.com/how-to-build-an-agent)

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.
