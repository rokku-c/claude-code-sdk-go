package claude

import (
	"context"
	"fmt"
	"time"
)

// HookEvent represents supported hook event types.
// Python SDK does not support SessionStart, SessionEnd, and Notification hooks.
type HookEvent string

const (
	HookEventPreToolUse       HookEvent = "PreToolUse"
	HookEventPostToolUse      HookEvent = "PostToolUse"
	HookEventUserPromptSubmit HookEvent = "UserPromptSubmit"
	HookEventStop             HookEvent = "Stop"
	HookEventSubagentStop     HookEvent = "SubagentStop"
	HookEventPreCompact       HookEvent = "PreCompact"
)

// HookInput is the interface for all hook input types.
// Each hook event provides specific input data implementing this interface.
type HookInput interface {
	// HookEventType returns the type of hook event
	HookEventType() HookEvent
	// SessionID returns the session identifier
	SessionID() string
	// TranscriptPath returns the path to the transcript file
	TranscriptPath() string
	// Cwd returns the current working directory
	Cwd() string
	// PermissionMode returns the current permission mode (optional)
	PermissionMode() string
}

// BaseHookInput contains common fields across all hook inputs.
type BaseHookInput struct {
	SessionID      string
	TranscriptPath string
	Cwd            string
	PermissionMode string
}

func (b *BaseHookInput) GetSessionID() string       { return b.SessionID }
func (b *BaseHookInput) GetTranscriptPath() string  { return b.TranscriptPath }
func (b *BaseHookInput) GetCwd() string             { return b.Cwd }
func (b *BaseHookInput) GetPermissionMode() string  { return b.PermissionMode }

// PreToolUseHookInput is the input data for PreToolUse hook events.
type PreToolUseHookInput struct {
	BaseHookInput
	HookEventName string                 // Always "PreToolUse"
	ToolName      string                 // e.g., "Bash", "Read"
	ToolInput     map[string]interface{} // Tool parameters
}

func (p *PreToolUseHookInput) HookEventType() HookEvent { return HookEventPreToolUse }
func (p *PreToolUseHookInput) SessionID() string         { return p.BaseHookInput.SessionID }
func (p *PreToolUseHookInput) TranscriptPath() string    { return p.BaseHookInput.TranscriptPath }
func (p *PreToolUseHookInput) Cwd() string               { return p.BaseHookInput.Cwd }
func (p *PreToolUseHookInput) PermissionMode() string    { return p.BaseHookInput.PermissionMode }

// PostToolUseHookInput is the input data for PostToolUse hook events.
type PostToolUseHookInput struct {
	BaseHookInput
	HookEventName string                 // Always "PostToolUse"
	ToolName      string                 // e.g., "Bash", "Read"
	ToolInput     map[string]interface{} // Tool parameters
	ToolResponse  interface{}            // Tool execution result
}

func (p *PostToolUseHookInput) HookEventType() HookEvent { return HookEventPostToolUse }
func (p *PostToolUseHookInput) SessionID() string         { return p.BaseHookInput.SessionID }
func (p *PostToolUseHookInput) TranscriptPath() string    { return p.BaseHookInput.TranscriptPath }
func (p *PostToolUseHookInput) Cwd() string               { return p.BaseHookInput.Cwd }
func (p *PostToolUseHookInput) PermissionMode() string    { return p.BaseHookInput.PermissionMode }

// UserPromptSubmitHookInput is the input data for UserPromptSubmit hook events.
type UserPromptSubmitHookInput struct {
	BaseHookInput
	HookEventName string // Always "UserPromptSubmit"
	Prompt        string // The user's prompt
}

func (u *UserPromptSubmitHookInput) HookEventType() HookEvent { return HookEventUserPromptSubmit }
func (u *UserPromptSubmitHookInput) SessionID() string         { return u.BaseHookInput.SessionID }
func (u *UserPromptSubmitHookInput) TranscriptPath() string    { return u.BaseHookInput.TranscriptPath }
func (u *UserPromptSubmitHookInput) Cwd() string               { return u.BaseHookInput.Cwd }
func (u *UserPromptSubmitHookInput) PermissionMode() string    { return u.BaseHookInput.PermissionMode }

// StopHookInput is the input data for Stop hook events.
type StopHookInput struct {
	BaseHookInput
	HookEventName   string // Always "Stop"
	StopHookActive  bool   // Whether stop hook is active
}

func (s *StopHookInput) HookEventType() HookEvent { return HookEventStop }
func (s *StopHookInput) SessionID() string         { return s.BaseHookInput.SessionID }
func (s *StopHookInput) TranscriptPath() string    { return s.BaseHookInput.TranscriptPath }
func (s *StopHookInput) Cwd() string               { return s.BaseHookInput.Cwd }
func (s *StopHookInput) PermissionMode() string    { return s.BaseHookInput.PermissionMode }

// SubagentStopHookInput is the input data for SubagentStop hook events.
type SubagentStopHookInput struct {
	BaseHookInput
	HookEventName   string // Always "SubagentStop"
	StopHookActive  bool   // Whether stop hook is active
}

func (s *SubagentStopHookInput) HookEventType() HookEvent { return HookEventSubagentStop }
func (s *SubagentStopHookInput) SessionID() string         { return s.BaseHookInput.SessionID }
func (s *SubagentStopHookInput) TranscriptPath() string    { return s.BaseHookInput.TranscriptPath }
func (s *SubagentStopHookInput) Cwd() string               { return s.BaseHookInput.Cwd }
func (s *SubagentStopHookInput) PermissionMode() string    { return s.BaseHookInput.PermissionMode }

// PreCompactHookInput is the input data for PreCompact hook events.
type PreCompactHookInput struct {
	BaseHookInput
	HookEventName       string  // Always "PreCompact"
	Trigger             string  // "manual" or "auto"
	CustomInstructions  *string // Optional custom instructions
}

func (p *PreCompactHookInput) HookEventType() HookEvent { return HookEventPreCompact }
func (p *PreCompactHookInput) SessionID() string         { return p.BaseHookInput.SessionID }
func (p *PreCompactHookInput) TranscriptPath() string    { return p.BaseHookInput.TranscriptPath }
func (p *PreCompactHookInput) Cwd() string               { return p.BaseHookInput.Cwd }
func (p *PreCompactHookInput) PermissionMode() string    { return p.BaseHookInput.PermissionMode }

// HookCallback is the function signature for hook callbacks.
//
// Parameters:
//   - ctx: Context for cancellation/timeout
//   - input: Hook-specific input data (implementing HookInput interface)
//   - toolUseID: Optional tool use identifier for tool-related hooks
//
// Returns:
//   - map[string]interface{}: Hook output with control fields and event-specific data
//   - error: Error if hook execution fails
type HookCallback func(ctx context.Context, input HookInput, toolUseID string) (map[string]interface{}, error)

// HookMatcher configures which hooks to run for specific tool patterns.
type HookMatcher struct {
	// Matcher specifies the tool pattern (e.g., "Bash" or "Write|MultiEdit|Edit")
	// Empty string matches all tools.
	Matcher string
	// Hooks is the list of hook callbacks to execute
	Hooks []HookCallback
	// Timeout is the optional timeout for all hooks in this matcher (default: 60s)
	Timeout time.Duration
}

// HooksConfig maps hook events to their matchers.
type HooksConfig map[HookEvent][]HookMatcher

// HookJSONOutput represents the structure of hook callback output.
// This mirrors the Python SDK's HookJSONOutput type.

// AsyncHookOutput indicates the hook should execute asynchronously.
type AsyncHookOutput struct {
	Async         bool   `json:"async"`                   // Always true for async
	AsyncTimeout  *int   `json:"asyncTimeout,omitempty"`  // Timeout in milliseconds
}

// SyncHookOutput is the standard synchronous hook output with control fields.
type SyncHookOutput struct {
	Continue        *bool                              `json:"continue,omitempty"`         // Whether to proceed (default: true)
	SuppressOutput  bool                               `json:"suppressOutput,omitempty"`   // Hide stdout from transcript
	StopReason      string                             `json:"stopReason,omitempty"`       // Message shown when continue is false
	Decision        string                             `json:"decision,omitempty"`         // "block" to indicate blocking behavior
	SystemMessage   string                             `json:"systemMessage,omitempty"`    // Warning message for user
	Reason          string                             `json:"reason,omitempty"`           // Feedback for Claude
	HookSpecificOutput map[string]interface{}          `json:"hookSpecificOutput,omitempty"` // Event-specific controls
}

// HookContext provides context for hook callbacks.
type HookContext struct {
	// Signal is reserved for future abort signal support. Currently always nil.
	Signal interface{}
}

// parseHookInput parses raw hook input data into the appropriate HookInput type.
func parseHookInput(data map[string]interface{}) (HookInput, error) {
	hookEventName, _ := data["hook_event_name"].(string)

	// Extract common fields
	sessionID, _ := data["session_id"].(string)
	transcriptPath, _ := data["transcript_path"].(string)
	cwd, _ := data["cwd"].(string)
	permissionMode, _ := data["permission_mode"].(string)

	base := BaseHookInput{
		SessionID:      sessionID,
		TranscriptPath: transcriptPath,
		Cwd:            cwd,
		PermissionMode: permissionMode,
	}

	switch hookEventName {
	case "PreToolUse":
		toolName, _ := data["tool_name"].(string)
		toolInput, _ := data["tool_input"].(map[string]interface{})
		return &PreToolUseHookInput{
			BaseHookInput: base,
			HookEventName: hookEventName,
			ToolName:      toolName,
			ToolInput:     toolInput,
		}, nil

	case "PostToolUse":
		toolName, _ := data["tool_name"].(string)
		toolInput, _ := data["tool_input"].(map[string]interface{})
		toolResponse := data["tool_response"]
		return &PostToolUseHookInput{
			BaseHookInput: base,
			HookEventName: hookEventName,
			ToolName:      toolName,
			ToolInput:     toolInput,
			ToolResponse:  toolResponse,
		}, nil

	case "UserPromptSubmit":
		prompt, _ := data["prompt"].(string)
		return &UserPromptSubmitHookInput{
			BaseHookInput: base,
			HookEventName: hookEventName,
			Prompt:        prompt,
		}, nil

	case "Stop":
		stopHookActive, _ := data["stop_hook_active"].(bool)
		return &StopHookInput{
			BaseHookInput:  base,
			HookEventName:  hookEventName,
			StopHookActive: stopHookActive,
		}, nil

	case "SubagentStop":
		stopHookActive, _ := data["stop_hook_active"].(bool)
		return &SubagentStopHookInput{
			BaseHookInput:  base,
			HookEventName:  hookEventName,
			StopHookActive: stopHookActive,
		}, nil

	case "PreCompact":
		trigger, _ := data["trigger"].(string)
		var customInstructions *string
		if ci, ok := data["custom_instructions"].(string); ok && ci != "" {
			customInstructions = &ci
		}
		return &PreCompactHookInput{
			BaseHookInput:      base,
			HookEventName:      hookEventName,
			Trigger:            trigger,
			CustomInstructions: customInstructions,
		}, nil

	default:
		return nil, fmt.Errorf("unknown hook event type: %s", hookEventName)
	}
}

// convertHookOutput prepares hook output for sending to CLI.
// In Go, we don't have the Python keyword conflict, so we use the field names directly.
func convertHookOutput(output map[string]interface{}) map[string]interface{} {
	// In Go, we don't need to convert field names like Python does
	// (Python uses async_/continue_ to avoid keyword conflicts)
	return output
}
