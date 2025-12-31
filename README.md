# Claude Code SDK Go

A Go SDK for Claude Code that enables programmatic interaction with Claude Code CLI via the Agent Client Protocol (ACP).

## Overview

This SDK provides a Go client for communicating with Claude Code CLI over subprocess. It supports the full Claude message protocol, control commands, tool permission handling, and hooks.

**Features:**
- Full message protocol support (assistant, result, system, stream events, user messages)
- Control protocol (Initialize, Interrupt, SetModel, SetPermissionMode, RewindFiles)
- Tool permission callbacks with allow/deny behavior
- Real-time message streaming via channels
- MCP server configuration
- Session management (continue, resume, fork)
- **Hooks system** for intercepting tool usage, user prompts, and other events
- **File checkpointing and rewind** capabilities
- **Custom agents** support
- **Sandbox settings** for bash isolation
- Extended options (budget, betas, plugins, etc.)

## Installation

```bash
go get github.com/claude-code-sdk-go
```

**Requirements:**
- Go 1.24 or later
- Claude Code CLI installed: `npm install -g @anthropic-ai/claude-code`

## Quick Start

### Simple Query

For simple one-shot queries, use `QuerySimple`:

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/claude-code-sdk-go"
)

func main() {
    ctx := context.Background()

    messages, err := claude.QuerySimple(ctx, "What is 2+2?", nil)
    if err != nil {
        log.Fatal(err)
    }

    for _, msg := range messages {
        if m, ok := msg.(*claude.AssistantMessage); ok {
            for _, block := range m.Content {
                if tb, ok := block.(*claude.TextBlock); ok {
                    fmt.Print(tb.Text)
                }
            }
        }
    }
}
```

### Interactive Client

For interactive conversations with full control:

```go
client := claude.NewClient(&claude.Options{
    Cwd:   "/path/to/project",
    Model: "claude-sonnet-4-20250514",
})

ctx := context.Background()
if err := client.Connect(ctx); err != nil {
    log.Fatal(err)
}
defer client.Disconnect()

// Send a message
client.SendMessage(map[string]interface{}{
    "type":              "user",
    "message":           map[string]interface{}{"role": "user", "content": "List all Go files"},
    "parent_tool_use_id": nil,
    "session_id":        "default",
})

// Receive responses
for msg := range client.ReceiveMessages() {
    switch m := msg.(type) {
    case *claude.AssistantMessage:
        // Handle assistant response
    case *claude.ResultMessage:
        // Conversation complete
        return
    }
}
```

## Hooks

Hooks allow you to intercept and modify behavior at specific points in the agent loop:

```go
options := &claude.Options{
    HooksConfig: claude.HooksConfig{
        claude.HookEventPreToolUse: {
            {
                Matcher: "Bash",
                Hooks: []claude.HookCallback{
                    func(ctx context.Context, input claude.HookInput, toolUseID string) (map[string]interface{}, error) {
                        preToolUse := input.(*claude.PreToolUseHookInput)
                        command := preToolUse.ToolInput["command"].(string)

                        // Block dangerous commands
                        if contains(command, "rm -rf") {
                            return map[string]interface{}{
                                "hookSpecificOutput": map[string]interface{}{
                                    "hookEventName":      "PreToolUse",
                                    "permissionDecision": "deny",
                                    "permissionDecisionReason": "Dangerous command blocked",
                                },
                            }, nil
                        }
                        return nil, nil
                    },
                },
            },
        },
    },
}
```

### Hook Events

| Event | Description |
|-------|-------------|
| `PreToolUse` | Before a tool is executed |
| `PostToolUse` | After a tool completes |
| `UserPromptSubmit` | When user submits a prompt |
| `Stop` | When the agent stops |
| `SubagentStop` | When a subagent stops |
| `PreCompact` | Before transcript compaction |

## File Checkpointing and Rewind

Track file changes and revert to previous states:

```go
options := &claude.Options{
    EnableFileCheckpointing: true,
    ExtraArgs: map[string]string{"replay-user-messages": ""},
}

// ... make changes ...

// Get checkpoint ID from UserMessage
// Then later:
client.RewindFiles(checkpointID)
```

## Client Options

All available options:

```go
options := &claude.Options{
    // Core
    CLIPath:                "",      // Auto-detected if empty
    Cwd:                    "/path",
    Model:                  "model",
    SystemPrompt:           "prompt",
    MaxTurns:               ptr(10),
    Env:                    []string{"VAR=value"},
    ContinueConversation:   false,
    Resume:                 "session-id",
    ForkSession:            false,
    AllowedTools:           []string{"Read", "Write"},
    DisallowedTools:        []string{"Bash"},
    PermissionMode:         "default",
    MCPServers:             mcpConfig,
    CanUseTool:             callback,
    IncludePartialMessages: false,

    // Extended Options (Python SDK parity)
    MaxBudgetUSD:            ptr(1.0),
    FallbackModel:          "haiku",
    Betas:                  []string{"context-1m-2025-08-07"},
    Settings:               "/path/to/settings.json",
    AddDirs:                []string{"/extra/path"},
    MaxBufferSize:          ptr(1000000),
    StderrCallback:         func(line string) {},
    Agents:                 agentDefs,
    SettingSources:         []claude.SettingSource{claude.SettingSourceUser},
    Sandbox:                sandboxSettings,
    Plugins:                []claude.PluginConfig{{Type: "local", Path: "/path"}},
    MaxThinkingTokens:      ptr(200000),
    OutputFormat:           outputFormatConfig,
    EnableFileCheckpointing: false,
    HooksConfig:            hooksConfig,
    ExtraArgs:              map[string]string{},
}
```

## Control Protocol

```go
// Interrupt current operation
client.Interrupt()

// Change model
client.SetModel("claude-opus-4-20250514")

// Set permission mode
client.SetPermissionMode("auto")

// Rewind files to checkpoint
client.RewindFiles("user-message-id")

// Get server info
info := client.GetServerInfo()

// Get supported models
models, _ := client.SupportedModels()
```

## Types

### Message Types

| Type | Description |
|------|-------------|
| `AssistantMessage` | Response from Claude |
| `ResultMessage` | Final result with cost/timing |
| `SystemMessage` | System notifications |
| `StreamEvent` | Real-time events |
| `UserMessage` | User message with UUID |

### Content Blocks

- `TextBlock` - Plain text
- `ThinkingBlock` - Extended thinking
- `ToolUseBlock` - Tool invocation
- `ToolResultBlock` - Tool result

### Additional Types

- `AgentDefinition` - Custom agent configuration
- `PermissionUpdate` - Dynamic permission changes
- `SandboxSettings` - Bash isolation settings
- `PluginConfig` - SDK plugin configuration
- All hook input types (`PreToolUseHookInput`, etc.)

## Development

Run tests:

```bash
go test ./...
```

## Examples

The `_examples/` directory contains complete, runnable examples:

```bash
# Simple one-shot query
cd _examples/simple_query && go run .

# Using hooks to block commands
cd _examples/hooks && go run .

# Using custom agents
cd _examples/agents && go run .

# File checkpointing and rewind
cd _examples/rewind && go run .
```

## Reference Implementations

- [claude-code-acp](https://github.com/zed-industries/claude-code-acp) - TypeScript
- [claude-agent-sdk-python](https://github.com/anthropics/claude-agent-sdk-python) - Python

## License

MIT
