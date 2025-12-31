package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/sirupsen/logrus"
)

// Transport handles communication with Claude Code CLI via subprocess.
type Transport struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	stderr  io.ReadCloser
	options *Options

	connected bool
	mu        sync.RWMutex

	// Message channels
	msgChan chan map[string]interface{}
	errChan chan error

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewTransport creates a new transport instance.
func NewTransport(options *Options) *Transport {
	return &Transport{
		options: options,
		msgChan: make(chan map[string]interface{}, 100),
		errChan: make(chan error, 1),
	}
}

// Connect starts the Claude CLI subprocess.
func (t *Transport) Connect(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.connected {
		return fmt.Errorf("transport already connected")
	}

	// Find CLI path
	cliPath := t.options.CLIPath
	if cliPath == "" {
		var err error
		cliPath, err = findCLI()
		if err != nil {
			return fmt.Errorf("claude CLI not found: %w", err)
		}
	}

	// Build command
	// Note: --verbose is required when using --output-format=stream-json
	args := []string{
		"--output-format", "stream-json",
		"--input-format", "stream-json",
		"--verbose", // Required for stream-json format (no value needed)
	}

	if t.options.SystemPrompt != "" {
		args = append(args, "--system-prompt", t.options.SystemPrompt)
	} else {
		args = append(args, "--system-prompt", "")
	}

	if t.options.Model != "" {
		args = append(args, "--model", t.options.Model)
		log.Printf("Setting model via --model flag: %s", t.options.Model)
	}

	if t.options.MaxTurns != nil {
		args = append(args, "--max-turns", fmt.Sprintf("%d", *t.options.MaxTurns))
	}

	if t.options.ContinueConversation {
		args = append(args, "--continue")
	}

	if t.options.Resume != "" {
		args = append(args, "--resume", t.options.Resume)
	}

	if t.options.ForkSession {
		args = append(args, "--fork-session")
	}

	if len(t.options.AllowedTools) > 0 {
		args = append(args, "--allowedTools", joinStrings(t.options.AllowedTools, ","))
	}

	if len(t.options.DisallowedTools) > 0 {
		args = append(args, "--disallowedTools", joinStrings(t.options.DisallowedTools, ","))
	}

	if t.options.PermissionMode != "" {
		logrus.Warnf("Setting permission mode via --permission-mode flag: %s", t.options.PermissionMode)
		args = append(args, "--permission-mode", t.options.PermissionMode)
	}

	if t.options.IncludePartialMessages {
		args = append(args, "--include-partial-messages")
	}

	// Handle MCP servers
	if len(t.options.MCPServers) > 0 {
		mcpConfig, err := json.Marshal(map[string]interface{}{
			"mcpServers": t.options.MCPServers,
		})
		if err == nil {
			args = append(args, "--mcp-config", string(mcpConfig))
		}
	}

	// New options from Python SDK

	if t.options.MaxBudgetUSD != nil {
		args = append(args, "--max-budget-usd", fmt.Sprintf("%f", *t.options.MaxBudgetUSD))
	}

	if t.options.FallbackModel != "" {
		args = append(args, "--fallback-model", t.options.FallbackModel)
	}

	for _, beta := range t.options.Betas {
		args = append(args, "--beta", beta)
	}

	if t.options.Settings != "" {
		args = append(args, "--settings", t.options.Settings)
	}

	for _, dir := range t.options.AddDirs {
		args = append(args, "--add-dir", dir)
	}

	if t.options.EnableFileCheckpointing {
		args = append(args, "--enable-file-checkpointing")
	}

	if t.options.MaxThinkingTokens != nil {
		args = append(args, "--max-thinking-tokens", fmt.Sprintf("%d", *t.options.MaxThinkingTokens))
	}

	if t.options.OutputFormat != nil {
		outputFormat, err := json.Marshal(t.options.OutputFormat)
		if err == nil {
			args = append(args, "--output-format", string(outputFormat))
		}
	}

	// Handle agents
	if len(t.options.Agents) > 0 {
		for name, agent := range t.options.Agents {
			agentConfig, err := json.Marshal(map[string]interface{}{
				"description": agent.Description,
				"prompt":      agent.Prompt,
				"tools":       agent.Tools,
				"model":       agent.Model,
			})
			if err == nil {
				args = append(args, "--agent", name+":"+string(agentConfig))
			}
		}
	}

	// Handle setting sources
	for _, source := range t.options.SettingSources {
		args = append(args, "--setting-source", string(source))
	}

	// Handle plugins
	for _, plugin := range t.options.Plugins {
		pluginConfig, err := json.Marshal(map[string]interface{}{
			"type": plugin.Type,
			"path": plugin.Path,
		})
		if err == nil {
			args = append(args, "--plugin", string(pluginConfig))
		}
	}

	// Handle sandbox settings
	if t.options.Sandbox != nil {
		if t.options.Sandbox.Enabled {
			args = append(args, "--sandbox-enabled")

			if t.options.Sandbox.AutoAllowBashIfSandboxed {
				args = append(args, "--sandbox-auto-allow-bash")
			}

			if len(t.options.Sandbox.ExcludedCommands) > 0 {
				args = append(args, "--sandbox-excluded-commands", joinStrings(t.options.Sandbox.ExcludedCommands, ","))
			}

			if t.options.Sandbox.AllowUnsandboxedCommands {
				args = append(args, "--sandbox-allow-unsandboxed")
			}

			if t.options.Sandbox.EnableWeakerNestedSandbox {
				args = append(args, "--sandbox-enable-weaker-nested")
			}

			// Network settings
			if t.options.Sandbox.Network != nil {
				if len(t.options.Sandbox.Network.AllowUnixSockets) > 0 {
					args = append(args, "--sandbox-network-allow-unix-sockets", joinStrings(t.options.Sandbox.Network.AllowUnixSockets, ","))
				}
				if t.options.Sandbox.Network.AllowAllUnixSockets {
					args = append(args, "--sandbox-network-allow-all-unix-sockets")
				}
				if t.options.Sandbox.Network.AllowLocalBinding {
					args = append(args, "--sandbox-network-allow-local-binding")
				}
				if t.options.Sandbox.Network.HTTPProxyPort != nil {
					args = append(args, "--sandbox-network-http-proxy", fmt.Sprintf("%d", *t.options.Sandbox.Network.HTTPProxyPort))
				}
				if t.options.Sandbox.Network.SOCKSProxyPort != nil {
					args = append(args, "--sandbox-network-socks-proxy", fmt.Sprintf("%d", *t.options.Sandbox.Network.SOCKSProxyPort))
				}
			}

			// Ignore violations
			if t.options.Sandbox.IgnoreViolations != nil {
				if len(t.options.Sandbox.IgnoreViolations.File) > 0 {
					args = append(args, "--sandbox-ignore-file-violations", joinStrings(t.options.Sandbox.IgnoreViolations.File, ","))
				}
				if len(t.options.Sandbox.IgnoreViolations.Network) > 0 {
					args = append(args, "--sandbox-ignore-network-violations", joinStrings(t.options.Sandbox.IgnoreViolations.Network, ","))
				}
			}
		}
	}

	// Handle extra args (arbitrary CLI flags)
	for flag, value := range t.options.ExtraArgs {
		if value == "" {
			args = append(args, "--"+flag)
		} else {
			args = append(args, "--"+flag, value)
		}
	}

	// Create command
	t.ctx, t.cancel = context.WithCancel(ctx)
	t.cmd = exec.CommandContext(t.ctx, cliPath, args...)

	// Set environment
	env := os.Environ()
	env = append(env, "CLAUDE_CODE_ENTRYPOINT=sdk-go-client")
	if t.options.Env != nil {
		env = append(env, t.options.Env...)
	}
	t.cmd.Env = env

	// Set working directory
	if t.options.Cwd != "" {
		t.cmd.Dir = t.options.Cwd
	}

	// Setup pipes
	var err error
	t.stdin, err = t.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}

	t.stdout, err = t.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}

	t.stderr, err = t.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	// Start process
	if err := t.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start Claude CLI: %w", err)
	}

	// Start reading stderr first to catch early errors
	t.wg.Add(1)
	go t.readStderr()

	// Start reading messages
	t.wg.Add(1)
	go t.readMessages()

	t.connected = true
	return nil
}

// Write sends a JSON message to the CLI.
func (t *Transport) Write(data map[string]interface{}) error {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.connected || t.stdin == nil {
		return fmt.Errorf("transport not connected")
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	jsonData = append(jsonData, '\n')
	if _, err := t.stdin.Write(jsonData); err != nil {
		return fmt.Errorf("failed to write: %w", err)
	}

	return nil
}

// ReadMessages returns a channel of messages from the CLI.
func (t *Transport) ReadMessages() <-chan map[string]interface{} {
	return t.msgChan
}

// Errors returns a channel of errors.
func (t *Transport) Errors() <-chan error {
	return t.errChan
}

// Close closes the transport connection.
func (t *Transport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.connected {
		return nil
	}

	t.connected = false
	if t.cancel != nil {
		t.cancel()
	}

	if t.stdin != nil {
		_ = t.stdin.Close()
	}

	// Wait for goroutines (they will close msgChan and errChan)
	t.wg.Wait()

	// Kill process if still running
	if t.cmd != nil && t.cmd.Process != nil {
		_ = t.cmd.Process.Kill()
		_ = t.cmd.Wait()
	}

	// Channels are closed by readMessages() and readStderr() via defer
	return nil
}

func (t *Transport) readMessages() {
	defer t.wg.Done()
	defer close(t.msgChan)

	scanner := bufio.NewScanner(t.stdout)
	buf := make([]byte, 0, 1<<20)
	scanner.Buffer(buf, 8<<20)

	for scanner.Scan() {
		line := scanner.Text()
		log.Println("line", line)
		if line == "" {
			continue
		}

		// Claude Code CLI sends one JSON object per line with --output-format stream-json
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(line), &data); err != nil {
			// If parsing fails, log and skip this line
			continue
		}

		// Successfully parsed, send to channel
		select {
		case t.msgChan <- data:
		case <-t.ctx.Done():
			return
		}
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		select {
		case t.errChan <- err:
		default:
		}
	}
}

func (t *Transport) readStderr() {
	defer t.wg.Done()
	defer close(t.errChan)

	scanner := bufio.NewScanner(t.stderr)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			// Send stderr lines as errors for debugging
			select {
			case t.errChan <- fmt.Errorf("claude stderr: %s", line):
			default:
			}
		}
	}
}

// findCLI searches for the Claude CLI binary.
func findCLI() (string, error) {
	// Check common locations
	locations := []string{
		"claude",
		filepath.Join(os.Getenv("HOME"), ".npm-global/bin/claude"),
		"/usr/local/bin/claude",
		filepath.Join(os.Getenv("HOME"), ".local/bin/claude"),
		filepath.Join(os.Getenv("HOME"), "node_modules/.bin/claude"),
		filepath.Join(os.Getenv("HOME"), ".yarn/bin/claude"),
		filepath.Join(os.Getenv("HOME"), ".claude/local/claude"),
	}

	for _, loc := range locations {
		if path, err := exec.LookPath(loc); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("claude CLI not found in PATH or common locations")
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}
