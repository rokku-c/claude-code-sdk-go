# Python SDK Feature Parity Implementation

**Date:** 2025-01-29
**Status:** In Progress

## Overview

This document describes the implementation of missing features from the Python SDK to bring the Go SDK to feature parity.

## Architecture

### Current Components

- **Transport** (`transport.go`): Manages subprocess communication with Claude CLI
- **Query** (`query.go`): Handles control protocol (requests/responses)
- **Client** (`client.go`): Coordinates message routing and public API
- **Types** (`types.go`): Message and content block types

### New Components

- **hooks.go**: Hook system with interface-based types
- **agents.go**: Agent definitions and related types
- **query_func.go**: Standalone `Query()` function for one-shot queries
- **options.go**: Extended Options struct (split from types.go)

## Features to Implement

### 1. Hooks System

Interface-based types for type safety with flexibility.

**Types:**
- `HookEvent`: PreToolUse, PostToolUse, UserPromptSubmit, Stop, SubagentStop, PreCompact
- `HookInput`: Interface for all hook inputs
- `PreToolUseHookInput`, `PostToolUseHookInput`, etc.: Concrete implementations
- `HookCallback`: `func(ctx context.Context, input HookInput, toolUseID string) (map[string]interface{}, error)`
- `HookMatcher`: Configures which hooks to run
- `HooksConfig`: `map[HookEvent][]HookMatcher`

**Integration:**
- Hooks registered during `Initialize()`
- Triggered via control_request/control_response protocol
- `handleHookCallback()` routes to registered callbacks

### 2. Additional Options

All new options added to `Options` struct with CLI flag mapping:

| Option | Type | CLI Flag |
|--------|------|----------|
| MaxBudgetUSD | *float64 | --max-budget-usd |
| FallbackModel | string | --fallback-model |
| Betas | []string | --beta (repeated) |
| Settings | string | --settings |
| AddDirs | []string | --add-dir (repeated) |
| MaxBufferSize | *int | internal buffer size |
| StderrCallback | func(string) | n/a (callback) |
| Agents | map[string]AgentDefinition | --agent (repeated) |
| SettingSources | []SettingSource | --setting-source (repeated) |
| Sandbox | *SandboxSettings | --sandbox-* flags |
| Plugins | []PluginConfig | --plugin (repeated) |
| MaxThinkingTokens | *int | --max-thinking-tokens |
| OutputFormat | map[string]interface{} | --output-format |
| EnableFileCheckpointing | bool | --enable-file-checkpointing |
| Hooks | HooksConfig | --hooks (control protocol) |

### 3. New Types

- `UserMessage`: User message with UUID and ParentToolUseID
- `AgentDefinition`: Custom agent configuration
- `PermissionUpdate`: Dynamic permission changes
- `SandboxSettings`: Bash isolation configuration
- `SandboxNetworkConfig`: Network access for sandbox
- `SandboxIgnoreViolations`: Violations to ignore
- `PluginConfig`: SDK plugin configuration
- `SettingSource`: user, project, local

### 4. Query Function

Standalone `Query()` function for one-shot queries:

```go
func Query(ctx context.Context, prompt string, options *Options) ([]Message, error)
```

Handles full lifecycle: connect, send, receive until ResultMessage, disconnect.

### 5. Rewind Files

- `Client.RewindFiles(userMessageID string) error`
- `Query.RewindFiles(userMessageID string) error`
- Requires `EnableFileCheckpointing = true`

### 6. GetServerInfo

- `Client.GetServerInfo() map[string]interface{}`
- Returns initialization result with commands, output styles, etc.

## Implementation Order

1. **options.go** - Extended Options struct
2. **types.go updates** - New types (UserMessage, AgentDefinition, etc.)
3. **hooks.go** - Hook system types and parsing
4. **query.go updates** - Hook registration, RewindFiles, control request handling
5. **transport.go updates** - CLI flag mapping for new options
6. **client.go updates** - RewindFiles, GetServerInfo methods
7. **query_func.go** - Standalone Query function
8. **agents.go** - Agent-related types (if needed separately)
9. **tests** - Unit and integration tests
10. **examples** - Usage examples

## File Structure

```
claude-agent-sdk-go/
├── client.go          (existing - updates for RewindFiles, GetServerInfo)
├── query.go           (existing - updates for hooks, rewind)
├── query_test.go      (existing - extend tests)
├── transport.go       (existing - updates for CLI flags)
├── types.go           (existing - add new types)
├── hooks.go           (new)
├── options.go         (new)
├── agents.go          (new)
├── query_func.go      (new)
├── hooks_test.go      (new)
├── query_func_test.go (new)
├── examples/
│   ├── hooks.go       (new)
│   ├── agents.go      (new)
│   ├── query_simple.go (new)
│   └── rewind.go      (new)
└── docs/
    └── 2025-01-29-feature-parity.md (this file)
```

## Notes

- SDK MCP Server support (in-process tools) is deferred (Option C from brainstorming)
- All implementations follow Python SDK semantics for compatibility
- Hook output uses Go-friendly field names (no underscore escaping needed)
- Tests follow existing patterns in query_test.go
