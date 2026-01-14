# Agent Documentation

This document provides detailed technical documentation about the Go AI Agent implementation.

## Architecture Overview

The agent is built using a simple, extensible architecture with clear separation of concerns:

```
User Input → CLI (Cobra) → Agent Core → API Client → Claude API
                                ↓           ↓
                            Tool Registry   ←─ Tool Results
                                ↓
                            Tool Execution
```

## Features

See [specs/README.md](./specs/README.md) for an overview exsting features

## Contributing

When contributing:
1. Follow Go idioms and best practices
2. Add tests for new functionality
4. Keep tool implementations focused and simple
5. Validate all user inputs
6. Handle errors gracefully

For new feature ideas, create a spec in the specs/ directory following the instructions of the [specs/README.md](./specs/README.md).
