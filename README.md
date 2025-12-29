# Claude Code SDK Go

A Go SDK for Claude Code that enables programmatic interaction with Claude Code CLI via the Agent Client Protocol (ACP).

## Overview

This SDK provides a Go client for communicating with Claude Code CLI over subprocess. It supports the full Claude message protocol, control commands, and tool permission handling.

**Features:**
- Full message protocol support (assistant, result, system, stream events)
- Control protocol (Initialize, Interrupt, SetModel, SetPermissionMode)
- Tool permission callbacks with allow/deny behavior
- Real-time message streaming via channels
- MCP server configuration
- Session management (continue, resume, fork)

## Installation

```bash
go get github.com/claude-code-sdk-go
```

**Requirements:**
- Go 1.24 or later
- Claude Code CLI installed: `npm install -g @anthropic-ai/claude-code`

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/claude-code-sdk-go/claude"
)

func main() {
    // Create client with options
    client := claude.NewClient(&claude.Options{
        Cwd:    "/path/to/project",
        Model:  "claude-sonnet-4-20250514",
    })

    // Connect to Claude Code CLI
    ctx := context.Background()
    if err := client.Connect(ctx); err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect()

    // Send a message
    if err := client.SendMessage(map[string]interface{}{
        "type": "user",
        "content": []map[string]interface{}{
            {"type": "text", "text": "List all Go files in this directory"},
        },
    }); err != nil {
        log.Fatal(err)
    }

    // Receive responses
    for msg := range client.ReceiveMessages() {
        switch m := msg.(type) {
        case *claude.AssistantMessage:
            for _, block := range m.Content {
                if tb, ok := block.(*claude.TextBlock); ok {
                    fmt.Print(tb.Text)
                }
            }
        case *claude.ResultMessage:
            fmt.Printf("\n[Done: %s, %d turns]\n", m.Subtype, m.NumTurns)
            return
        }
    }
}
```

## Usage

### Client Options

```go
options := &claude.Options{
    // Path to Claude CLI (auto-detected if empty)
    CLIPath: "",

    // Working directory for Claude Code
    Cwd: "/path/to/project",

    // Model to use
    Model: "claude-sonnet-4-20250514",

    // Custom system prompt
    SystemPrompt: "You are a helpful coding assistant.",

    // Maximum conversation turns
    MaxTurns: ptr(10),

    // Extra environment variables
    Env: []string{"MY_VAR=value"},

    // Continue existing conversation
    ContinueConversation: true,

    // Resume from session ID
    Resume: "session-id",

    // Fork from existing session
    ForkSession: false,

    // Allow only specific tools
    AllowedTools: []string{"Read", "Write"},

    // Disallow specific tools
    DisallowedTools: []string{"Bash"},

    // Permission mode: "default", "auto", "bypass"
    PermissionMode: "default",

    // MCP servers configuration
    MCPServers: map[string]interface{}{
        "my-server": map[string]interface{}{
            "command": "node",
            "args":    []string{"server.js"},
        },
    },

    // Tool permission callback
    CanUseTool: func(toolName string, input map[string]interface{}, ctx claude.ToolPermissionContext) (claude.PermissionResult, error) {
        // Allow all Read operations
        if toolName == "Read" {
            return &claude.PermissionResultAllow{}, nil
        }
        // Ask user for other tools
        return promptUser(toolName, input)
    },

    // Include partial messages in stream
    IncludePartialMessages: false,
}
```

### Handling Tool Permissions

Implement a permission callback to control tool usage:

```go
options := &claude.Options{
    CanUseTool: func(toolName string, input map[string]interface{}, ctx claude.ToolPermissionContext) (claude.PermissionResult, error) {
        // Allow Read operations
        if toolName == "Read" {
            return &claude.PermissionResultAllow{}, nil
        }

        // Deny dangerous operations
        if toolName == "Bash" && isDangerous(input) {
            return &claude.PermissionResultDeny{
                Message:   "This command is not allowed",
                Interrupt: true,
            }, nil
        }

        // Modify input before allowing
        if toolName == "Write" {
            return &claude.PermissionResultAllow{
                UpdatedInput: sanitizeInput(input),
            }, nil
        }

        // Default: prompt user
        return promptUser(toolName, input)
    },
}
```

### Control Protocol

```go
// Interrupt current operation
client.Interrupt()

// Change model
client.SetModel("claude-opus-4-20250514")

// Set permission mode
client.SetPermissionMode("auto")

// Get supported models
models, err := client.SupportedModels()

// Get supported commands
commands, err := client.SupportedCommands()
```

### Message Types

The SDK provides typed message structures:

| Type | Description |
|------|-------------|
| `AssistantMessage` | Response from Claude with text, thinking, and tool_use blocks |
| `ResultMessage` | Final result with status, timing, cost, usage info |
| `SystemMessage` | System notifications and status updates |
| `StreamEvent` | Real-time streaming events |

Content blocks within messages:
- `TextBlock` - Plain text content
- `ThinkingBlock` - Extended thinking (with signature)
- `ToolUseBlock` - Tool invocation request
- `ToolResultBlock` - Tool execution result

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      Client                             │
├─────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌──────────────┐   │
│  │  Transport  │──│   Query     │──│ Message Chan │   │
│  └─────────────┘  └─────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────┘
         │                    │
         ▼                    ▼
┌─────────────────┐  ┌─────────────────────────────────┐
│ Claude CLI      │  │ Control Protocol                 │
│ (subprocess)    │  │ - Initialize                     │
│                 │  │ - Interrupt                      │
│ stdin/stdout    │  │ - SetModel/SetPermissionMode     │
└─────────────────┘  └─────────────────────────────────┘
```

- **Transport** - Manages subprocess communication (stdin/stdout)
- **Query** - Handles control protocol requests/responses
- **Client** - Coordinates message routing and provides the public API

## Development

Run tests:

```bash
go test ./...
```

Run with verbose output:

```bash
go test -v ./...
```

## Reference Implementations

- [claude-code-acp](https://github.com/zed-industries/claude-code-acp) - TypeScript
- [claude-agent-sdk-python](https://github.com/anthropics/claude-agent-sdk-python) - Python

## License

MIT
