package claude

// Message represents a Claude Code message.
type Message interface {
	Type() string
}

// AssistantMessage represents an assistant message from Claude Code.
type AssistantMessage struct {
	Content         []ContentBlock
	Model           string
	ParentToolUseID *string
}

func (m *AssistantMessage) Type() string { return "assistant" }

// ResultMessage represents a result message from Claude Code.
type ResultMessage struct {
	Subtype          string
	DurationMs       int64
	DurationAPIMs    int64
	IsError          bool
	NumTurns         int
	SessionID        string
	TotalCostUSD     *float64
	Usage            map[string]interface{}
	Result           map[string]interface{}
	StructuredOutput map[string]interface{}
	Errors           []string
}

func (m *ResultMessage) Type() string { return "result" }

// SystemMessage represents a system message from Claude Code.
type SystemMessage struct {
	Subtype string
	Data    map[string]interface{}
}

func (m *SystemMessage) Type() string { return "system" }

// StreamEvent represents a stream event from Claude Code.
type StreamEvent struct {
	UUID            string
	SessionID       string
	Event           map[string]interface{}
	ParentToolUseID *string
}

func (m *StreamEvent) Type() string { return "stream_event" }

// ContentBlock represents a content block in a message.
type ContentBlock interface {
	BlockType() string
}

// TextBlock represents a text content block.
type TextBlock struct {
	Text string
}

func (b *TextBlock) BlockType() string { return "text" }

// ThinkingBlock represents a thinking content block.
type ThinkingBlock struct {
	Thinking  string
	Signature string
}

func (b *ThinkingBlock) BlockType() string { return "thinking" }

// ToolUseBlock represents a tool use content block.
type ToolUseBlock struct {
	ID    string
	Name  string
	Input map[string]interface{}
}

func (b *ToolUseBlock) BlockType() string { return "tool_use" }

// ToolResultBlock represents a tool result content block.
type ToolResultBlock struct {
	ToolUseID string
	Content   interface{}
	IsError   bool
}

func (b *ToolResultBlock) BlockType() string { return "tool_result" }

// Options configures the Claude Code client.
type Options struct {
	CLIPath                string
	Cwd                    string
	Model                  string
	SystemPrompt           string
	MaxTurns               *int
	Env                    []string
	ContinueConversation   bool
	Resume                 string
	ForkSession            bool
	AllowedTools           []string
	DisallowedTools        []string
	PermissionMode         string
	MCPServers             map[string]interface{}
	Hooks                  map[string]interface{}
	CanUseTool             CanUseToolCallback
	IncludePartialMessages bool
}

// CanUseToolCallback is the callback function for tool permission requests.
type CanUseToolCallback func(toolName string, toolInput map[string]interface{}, context ToolPermissionContext) (PermissionResult, error)

// ToolPermissionContext provides context for tool permission requests.
type ToolPermissionContext struct {
	Signal      interface{} // Abort signal (not implemented yet)
	Suggestions []PermissionSuggestion
	ToolUseID   string
}

// PermissionSuggestion represents a permission suggestion from Claude Code.
type PermissionSuggestion struct {
	Type        string
	ToolName    string
	Behavior    string
	Destination string
	Mode        string
	Rules       []PermissionRule
}

// PermissionRule represents a permission rule.
type PermissionRule struct {
	ToolName string
}

// PermissionResult represents the result of a permission request.
type PermissionResult interface {
	Behavior() string
}

// PermissionResultAllow represents an allowed permission result.
type PermissionResultAllow struct {
	UpdatedInput       map[string]interface{}
	UpdatedPermissions []PermissionSuggestion
}

func (r *PermissionResultAllow) Behavior() string { return "allow" }

// PermissionResultDeny represents a denied permission result.
type PermissionResultDeny struct {
	Message   string
	Interrupt bool
}

func (r *PermissionResultDeny) Behavior() string { return "deny" }
