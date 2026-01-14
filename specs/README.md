# Feature Specifications

This directory contains specifications for future enhancements to the Go AI Agent. These features are not yet implemented but are documented here for future development.

## Components

| Component | Spec File | Code Location | Description |
|------|-----------|---------------|-------------|
| Base Agent & CLI | [base-agent-cli.md](base-agent-cli.md) | `cmd/root.go`, `internal/agent/agent.go` | Core agent with Cobra CLI, conversation loop, and tool calling |
| Tool Registry | [tool-registry.md](tool-registry.md) | `internal/tools/types.go`, `internal/tools/registry.go` | Tool registration, management, and execution routing mechanism |
| File Tools | [file-tools.md](file-tools.md) | `internal/tools/file_*.go` | Three file operation tools (read, write, list) with security validation |
| Conversation Logging | [conversation-logging.md](conversation-logging.md) | `internal/agent/agent.go` | Logs conversation wireformat to separate file in human-readable key-value format |

## Purpose of These Specs

Feature specs are **interface documents for human engineers to guide AI agents** during implementation. They provide clear descriptions, architectural constraints, critical guardrails, and success criteria - NOT exhaustive implementation documentation.

## Documentation Guidelines

When working with features:

- **Writing a new feature spec?** → Read [how-to-write-specs.md](how-to-write-specs.md)
- **Planning feature implementation?** → Read [how-to-write-implementation-plans.md](how-to-write-implementation-plans.md)

## Quick Reference

| Document Type | Purpose | When to Create | Length |
|--------------|---------|----------------|--------|
| **Feature Spec** | Define WHAT and WHY | Before implementation starts | 1-2 pages |
| **Implementation Plan** | Define HOW and WHEN | At start of implementation | As needed |

## Contributing

When adding a new feature:
1. Create a spec using the guidelines in [how-to-write-specs.md](how-to-write-specs.md)
2. Add an entry to the Components table below
3. Create an implementation plan if needed (see [how-to-write-implementation-plans.md](how-to-write-implementation-plans.md))

## Ideas Without specs

- bash commands
- Interactive conversation mode
- Automatic tool execution
- Basic error handling
- Colored terminal output
