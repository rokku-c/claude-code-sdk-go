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
	// ===== Existing Core Options =====

	// Path to Claude CLI (auto-detected if empty)
	CLIPath string
	// Working directory for Claude Code
	Cwd string
	// Model to use
	Model string
	// Custom system prompt
	SystemPrompt string
	// Maximum conversation turns
	MaxTurns *int
	// Extra environment variables
	Env []string
	// Continue existing conversation
	ContinueConversation bool
	// Resume from session ID
	Resume string
	// Fork from existing session
	ForkSession bool
	// Allow only specific tools
	AllowedTools []string
	// Disallow specific tools
	DisallowedTools []string
	// Permission mode: "default", "auto", "bypass"
	PermissionMode string
	// MCP servers configuration
	MCPServers map[string]interface{}
	// Existing hooks (deprecated - use HooksConfig field instead)
	Hooks map[string]interface{}
	// Tool permission callback
	CanUseTool CanUseToolCallback
	// Include partial messages in stream
	IncludePartialMessages bool

	// ===== New Options from Python SDK =====

	// Maximum budget in USD for this session
	MaxBudgetUSD *float64
	// Fallback model if primary model fails
	FallbackModel string
	// SDK beta features to enable (e.g., "context-1m-2025-08-07")
	Betas []string
	// Settings file path
	Settings string
	// Additional directories to include
	AddDirs []string
	// Max bytes when buffering CLI stdout
	MaxBufferSize *int
	// Callback for stderr output from CLI
	StderrCallback func(line string)
	// Custom agent definitions
	Agents map[string]AgentDefinition
	// Setting sources to load (user, project, local)
	SettingSources []SettingSource
	// Sandbox configuration for bash command isolation
	Sandbox *SandboxSettings
	// Plugin configurations
	Plugins []PluginConfig
	// Max tokens for thinking blocks
	MaxThinkingTokens *int
	// Output format for structured outputs (matches Messages API structure)
	OutputFormat map[string]interface{}
	// Enable file checkpointing to track file changes
	EnableFileCheckpointing bool
	// Hooks configuration (replaces the Hooks map[string]interface{})
	HooksConfig HooksConfig
	// ExtraArgs allows passing arbitrary CLI flags
	// Key is the flag name (without leading dashes), value is the flag value
	// For boolean flags, use empty string as value
	// For flags that can be repeated, use a slice (not supported in map, use CLI path directly)
	ExtraArgs map[string]string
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

// ===== Additional Types from Python SDK =====

// UserMessage represents a user message from Claude Code.
type UserMessage struct {
	Content         string
	UUID            string
	ParentToolUseID string
}

func (m *UserMessage) Type() string { return "user" }

// AssistantMessageError represents an error that occurred during assistant message generation.
type AssistantMessageError string

const (
	AssistantErrorAuthenticationFailed AssistantMessageError = "authentication_failed"
	AssistantErrorBillingError         AssistantMessageError = "billing_error"
	AssistantErrorRateLimit            AssistantMessageError = "rate_limit"
	AssistantErrorInvalidRequest       AssistantMessageError = "invalid_request"
	AssistantErrorServerError          AssistantMessageError = "server_error"
	AssistantErrorUnknown              AssistantMessageError = "unknown"
)

// SettingSource represents where to load settings from.
type SettingSource string

const (
	SettingSourceUser   SettingSource = "user"
	SettingSourceProject SettingSource = "project"
	SettingSourceLocal  SettingSource = "local"
)

// PermissionUpdateType represents the type of permission update.
type PermissionUpdateType string

const (
	PermissionUpdateAddRules         PermissionUpdateType = "addRules"
	PermissionUpdateReplaceRules     PermissionUpdateType = "replaceRules"
	PermissionUpdateRemoveRules      PermissionUpdateType = "removeRules"
	PermissionUpdateSetMode          PermissionUpdateType = "setMode"
	PermissionUpdateAddDirectories   PermissionUpdateType = "addDirectories"
	PermissionUpdateRemoveDirectories PermissionUpdateType = "removeDirectories"
)

// PermissionUpdateDestination represents where to apply permission updates.
type PermissionUpdateDestination string

const (
	PermissionDestinationUserSettings    PermissionUpdateDestination = "userSettings"
	PermissionDestinationProjectSettings PermissionUpdateDestination = "projectSettings"
	PermissionDestinationLocalSettings   PermissionUpdateDestination = "localSettings"
	PermissionDestinationSession         PermissionUpdateDestination = "session"
)

// PermissionUpdate represents a permission update configuration.
type PermissionUpdate struct {
	Type        PermissionUpdateType
	Rules       []PermissionRuleValue
	Behavior    string
	Mode        string
	Directories []string
	Destination PermissionUpdateDestination
}

// PermissionRuleValue represents a permission rule value.
type PermissionRuleValue struct {
	ToolName    string
	RuleContent *string
}

// ToDict converts PermissionUpdate to dictionary format matching TypeScript control protocol.
func (p *PermissionUpdate) ToDict() map[string]interface{} {
	result := map[string]interface{}{
		"type": string(p.Type),
	}

	if p.Destination != "" {
		result["destination"] = string(p.Destination)
	}

	switch p.Type {
	case PermissionUpdateAddRules, PermissionUpdateReplaceRules, PermissionUpdateRemoveRules:
		if len(p.Rules) > 0 {
			rules := make([]map[string]interface{}, 0, len(p.Rules))
			for _, rule := range p.Rules {
				ruleDict := map[string]interface{}{
					"toolName": rule.ToolName,
				}
				if rule.RuleContent != nil {
					ruleDict["ruleContent"] = *rule.RuleContent
				}
				rules = append(rules, ruleDict)
			}
			result["rules"] = rules
		}
		if p.Behavior != "" {
			result["behavior"] = p.Behavior
		}

	case PermissionUpdateSetMode:
		if p.Mode != "" {
			result["mode"] = p.Mode
		}

	case PermissionUpdateAddDirectories, PermissionUpdateRemoveDirectories:
		if len(p.Directories) > 0 {
			result["directories"] = p.Directories
		}
	}

	return result
}

// SandboxNetworkConfig represents network configuration for sandbox.
type SandboxNetworkConfig struct {
	AllowUnixSockets     []string
	AllowAllUnixSockets  bool
	AllowLocalBinding    bool
	HTTPProxyPort        *int
	SOCKSProxyPort       *int
}

// SandboxIgnoreViolations represents violations to ignore in sandbox.
type SandboxIgnoreViolations struct {
	File    []string
	Network []string
}

// SandboxSettings represents sandbox settings configuration.
type SandboxSettings struct {
	Enabled                   bool
	AutoAllowBashIfSandboxed  bool
	ExcludedCommands          []string
	AllowUnsandboxedCommands  bool
	Network                   *SandboxNetworkConfig
	IgnoreViolations          *SandboxIgnoreViolations
	EnableWeakerNestedSandbox bool
}

// PluginConfig represents SDK plugin configuration.
type PluginConfig struct {
	Type string // "local" currently supported
	Path string
}

// AgentDefinition represents a custom agent definition.
type AgentDefinition struct {
	Description string
	Prompt      string
	Tools       []string
	Model       string // "sonnet", "opus", "haiku", "inherit"
}
