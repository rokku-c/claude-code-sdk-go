package claude

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// Query handles bidirectional control protocol on top of Transport.
type Query struct {
	transport         *Transport
	isStreamingMode   bool
	initializeTimeout time.Duration
	controlMsgChan    chan map[string]interface{} // Channel for control messages from Client
	options           *Options                    // Options reference for hooks config

	// Control protocol state
	pendingControlResponses map[string]chan map[string]interface{}
	pendingControlResults   map[string]interface{}
	mu                      sync.RWMutex

	requestCounter       int64
	initialized          bool
	closed               bool
	initializationResult map[string]interface{}
	wg                   sync.WaitGroup // For waiting on readMessages goroutine

	// Callbacks
	canUseTool    CanUseToolCallback
	hookCallbacks map[string]HookCallback
}

// NewQuery creates a new Query instance.
func NewQuery(
	transport *Transport,
	isStreamingMode bool,
	initializeTimeout time.Duration,
	controlMsgChan chan map[string]interface{},
	canUseTool CanUseToolCallback,
) *Query {
	return &Query{
		transport:               transport,
		isStreamingMode:         isStreamingMode,
		initializeTimeout:       initializeTimeout,
		controlMsgChan:          controlMsgChan,
		canUseTool:              canUseTool,
		pendingControlResponses: make(map[string]chan map[string]interface{}),
		pendingControlResults:   make(map[string]interface{}),
		hookCallbacks:           make(map[string]HookCallback),
	}
}

// SetOptions sets the options reference for hooks configuration.
func (q *Query) SetOptions(options *Options) {
	q.options = options
}

// Start starts reading messages from controlMsgChan.
func (q *Query) Start() error {
	if q.controlMsgChan == nil {
		return fmt.Errorf("controlMsgChan not set")
	}
	q.wg.Add(1)
	go q.readMessages()
	return nil
}

// Initialize initializes the control protocol if in streaming mode.
func (q *Query) Initialize(options *Options) (map[string]interface{}, error) {
	if !q.isStreamingMode {
		return nil, nil
	}

	q.options = options

	// Build hooks configuration for initialization
	hooksConfig := q.buildHooksConfig(options)

	request := map[string]interface{}{
		"subtype": "initialize",
		"hooks":   hooksConfig,
	}

	response, err := q.sendControlRequest(request, q.initializeTimeout)
	if err != nil {
		return nil, err
	}

	q.mu.Lock()
	q.initialized = true
	q.initializationResult = response
	q.mu.Unlock()
	return response, nil
}

// buildHooksConfig builds the hooks configuration for initialization.
func (q *Query) buildHooksConfig(options *Options) map[string]interface{} {
	if options.HooksConfig == nil {
		return nil
	}

	config := make(map[string]interface{})
	nextCallbackID := 0

	for event, matchers := range options.HooksConfig {
		var matcherConfigs []map[string]interface{}
		for _, matcher := range matchers {
			ids := []string{}
			for _, hook := range matcher.Hooks {
				id := fmt.Sprintf("hook_%d", nextCallbackID)
				nextCallbackID++
				q.hookCallbacks[id] = hook
				ids = append(ids, id)
			}

			mc := map[string]interface{}{
				"hookCallbackIds": ids,
			}
			if matcher.Matcher != "" {
				mc["matcher"] = matcher.Matcher
			}
			if matcher.Timeout > 0 {
				mc["timeout"] = matcher.Timeout.Seconds()
			}
			matcherConfigs = append(matcherConfigs, mc)
		}
		config[string(event)] = matcherConfigs
	}

	return config
}

// SetInitializationResult sets the initialization result (called by Client after Connect).
func (q *Query) SetInitializationResult(result map[string]interface{}) {
	q.mu.Lock()
	q.initializationResult = result
	q.mu.Unlock()
}

// GetInitializationResult returns the initialization result.
func (q *Query) GetInitializationResult() map[string]interface{} {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.initializationResult
}

// Interrupt sends an interrupt control request.
func (q *Query) Interrupt() error {
	_, err := q.sendControlRequest(map[string]interface{}{
		"subtype": "interrupt",
	}, 60*time.Second)
	return err
}

// SetModel sends a set_model control request.
func (q *Query) SetModel(model string) error {
	_, err := q.sendControlRequest(map[string]interface{}{
		"subtype": "set_model",
		"model":   model,
	}, 60*time.Second)
	return err
}

// SetPermissionMode sends a set_permission_mode control request.
func (q *Query) SetPermissionMode(mode string) error {
	_, err := q.sendControlRequest(map[string]interface{}{
		"subtype": "set_permission_mode",
		"mode":    mode,
	}, 60*time.Second)
	return err
}

// RewindFiles rewinds tracked files to their state at a specific user message.
// Requires EnableFileCheckpointing to be true.
func (q *Query) RewindFiles(userMessageID string) error {
	_, err := q.sendControlRequest(map[string]interface{}{
		"subtype":         "rewind_files",
		"user_message_id": userMessageID,
	}, 60*time.Second)
	return err
}

// SupportedModels returns supported models from initialization result.
func (q *Query) SupportedModels() ([]Model, error) {
	// Try to get from initialization result first
	q.mu.RLock()
	initResult := q.initializationResult
	q.mu.RUnlock()

	if initResult != nil {
		if modelsRaw, ok := initResult["models"].([]interface{}); ok {
			models := make([]Model, 0, len(modelsRaw))
			for _, mRaw := range modelsRaw {
				m, ok := mRaw.(map[string]interface{})
				if !ok {
					continue
				}
				models = append(models, Model{
					Value:       getString(m, "value"),
					DisplayName: getString(m, "displayName"),
					Description: getString(m, "description"),
				})
			}
			return models, nil
		}
	}

	// Fallback to querying if not in initialization result
	response, err := q.sendControlRequest(map[string]interface{}{
		"subtype": "supported_models",
	}, 60*time.Second)
	if err != nil {
		return nil, err
	}

	// Parse response
	modelsRaw, ok := response["models"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	models := make([]Model, 0, len(modelsRaw))
	for _, mRaw := range modelsRaw {
		m, ok := mRaw.(map[string]interface{})
		if !ok {
			continue
		}
		models = append(models, Model{
			Value:       getString(m, "value"),
			DisplayName: getString(m, "displayName"),
			Description: getString(m, "description"),
		})
	}

	return models, nil
}

// SupportedCommands returns supported commands from initialization result.
func (q *Query) SupportedCommands() ([]Command, error) {
	// Try to get from initialization result first
	q.mu.RLock()
	initResult := q.initializationResult
	q.mu.RUnlock()

	if initResult != nil {
		if commandsRaw, ok := initResult["commands"].([]interface{}); ok {
			commands := make([]Command, 0, len(commandsRaw))
			for _, cRaw := range commandsRaw {
				c, ok := cRaw.(map[string]interface{})
				if !ok {
					continue
				}
				cmd := Command{
					Name:        getString(c, "name"),
					Description: getString(c, "description"),
				}
				if hint, ok := c["argumentHint"].(string); ok {
					cmd.ArgumentHint = hint
				}
				commands = append(commands, cmd)
			}
			return commands, nil
		}
	}

	// Fallback to querying if not in initialization result
	response, err := q.sendControlRequest(map[string]interface{}{
		"subtype": "supported_commands",
	}, 60*time.Second)
	if err != nil {
		return nil, err
	}

	// Parse response
	commandsRaw, ok := response["commands"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	commands := make([]Command, 0, len(commandsRaw))
	for _, cRaw := range commandsRaw {
		c, ok := cRaw.(map[string]interface{})
		if !ok {
			continue
		}
		cmd := Command{
			Name:        getString(c, "name"),
			Description: getString(c, "description"),
		}
		if hint, ok := c["argumentHint"].(string); ok {
			cmd.ArgumentHint = hint
		}
		commands = append(commands, cmd)
	}

	return commands, nil
}

// Model represents a supported model.
type Model struct {
	Value       string
	DisplayName string
	Description string
}

// Command represents a supported command.
type Command struct {
	Name         string
	Description  string
	ArgumentHint string
}

func (q *Query) readMessages() {
	defer q.wg.Done()

	for data := range q.controlMsgChan {
		if q.closed {
			return
		}

		msgType, ok := data["type"].(string)
		if !ok {
			continue
		}

		// Handle control protocol messages
		if msgType == "control_response" {
			q.handleControlResponse(data)
		} else if msgType == "control_request" {
			q.handleControlRequest(data)
		}
	}
}

// handleControlResponse handles a control response message.
func (q *Query) handleControlResponse(data map[string]interface{}) {
	response, ok := data["response"].(map[string]interface{})
	if !ok {
		return
	}

	requestID, ok := response["request_id"].(string)
	if !ok {
		return
	}

	q.mu.Lock()
	ch, exists := q.pendingControlResponses[requestID]
	if !exists {
		q.mu.Unlock()
		return
	}

	// Store result before signaling
	if subtype, ok := response["subtype"].(string); ok && subtype == "error" {
		q.pendingControlResults[requestID] = fmt.Errorf("%v", response["error"])
	} else {
		q.pendingControlResults[requestID] = response
	}

	// Don't delete from pendingControlResponses yet - wait until sendControlRequest reads it
	q.mu.Unlock()

	// Signal that response is ready
	if ch != nil {
		select {
		case ch <- response:
		default:
		}
	}
}

// handleControlRequest handles an incoming control request from CLI.
func (q *Query) handleControlRequest(data map[string]interface{}) {
	requestID, ok := data["request_id"].(string)
	if !ok {
		return
	}

	request, ok := data["request"].(map[string]interface{})
	if !ok {
		return
	}

	subtype, ok := request["subtype"].(string)
	if !ok {
		return
	}

	var responseData map[string]interface{}
	var err error

	switch subtype {
	case "can_use_tool":
		responseData, err = q.handleCanUseTool(request)
	case "hook_callback":
		responseData, err = q.handleHookCallback(request)
	case "mcp_message":
		responseData, err = q.handleMCPMessage(request)
	default:
		err = fmt.Errorf("unsupported control request subtype: %s", subtype)
	}

	// Send response
	if err != nil {
		q.sendControlResponse(requestID, "error", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		q.sendControlResponse(requestID, "success", responseData)
	}
}

// handleCanUseTool handles a can_use_tool control request.
func (q *Query) handleCanUseTool(request map[string]interface{}) (map[string]interface{}, error) {
	if q.canUseTool == nil {
		return nil, fmt.Errorf("canUseTool callback is not provided")
	}

	toolName, _ := request["tool_name"].(string)
	toolInput, _ := request["input"].(map[string]interface{})
	toolUseID, _ := request["tool_use_id"].(string)

	// Extract suggestions
	suggestionsRaw, _ := request["permission_suggestions"].([]interface{})
	suggestions := make([]PermissionSuggestion, 0, len(suggestionsRaw))
	for _, sRaw := range suggestionsRaw {
		if s, ok := sRaw.(map[string]interface{}); ok {
			suggestions = append(suggestions, parsePermissionSuggestion(s))
		}
	}

	context := ToolPermissionContext{
		Signal:      nil, // TODO: Add abort signal support
		Suggestions: suggestions,
		ToolUseID:   toolUseID,
	}

	result, err := q.canUseTool(toolName, toolInput, context)
	if err != nil {
		return nil, err
	}

	// Convert PermissionResult to expected format
	switch r := result.(type) {
	case *PermissionResultAllow:
		responseData := map[string]interface{}{
			"behavior": "allow",
		}
		if r.UpdatedInput != nil {
			responseData["updatedInput"] = r.UpdatedInput
		} else {
			responseData["updatedInput"] = toolInput
		}
		if len(r.UpdatedPermissions) > 0 {
			perms := make([]map[string]interface{}, 0, len(r.UpdatedPermissions))
			for _, p := range r.UpdatedPermissions {
				perms = append(perms, permissionSuggestionToMap(p))
			}
			responseData["updatedPermissions"] = perms
		}
		return responseData, nil
	case *PermissionResultDeny:
		responseData := map[string]interface{}{
			"behavior": "deny",
			"message":  r.Message,
		}
		if r.Interrupt {
			responseData["interrupt"] = true
		}
		return responseData, nil
	default:
		return nil, fmt.Errorf("invalid permission result type")
	}
}

// handleHookCallback handles a hook_callback control request.
func (q *Query) handleHookCallback(request map[string]interface{}) (map[string]interface{}, error) {
	callbackID, _ := request["callback_id"].(string)
	callback, ok := q.hookCallbacks[callbackID]
	if !ok {
		return nil, fmt.Errorf("no hook callback found for ID: %s", callbackID)
	}

	inputData, _ := request["input"].(map[string]interface{})
	toolUseID, _ := request["tool_use_id"].(string)

	// Parse input into appropriate HookInput type
	input, err := parseHookInput(inputData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse hook input: %w", err)
	}

	// Call the hook with proper context
	ctx := context.Background()
	output, err := callback(ctx, input, toolUseID)
	if err != nil {
		return nil, err
	}

	// Convert hook output for CLI (handle async_, continue_ fields)
	result := make(map[string]interface{})
	for k, v := range output {
		// Convert async_ to async, continue_ to continue (for Python compatibility)
		if k == "async_" {
			result["async"] = v
		} else if k == "continue_" {
			result["continue"] = v
		} else {
			result[k] = v
		}
	}

	return result, nil
}

// handleMCPMessage handles an MCP message control request.
func (q *Query) handleMCPMessage(request map[string]interface{}) (map[string]interface{}, error) {
	// TODO: Implement MCP message handling
	return nil, fmt.Errorf("MCP message handling not yet implemented")
}

// sendControlResponse sends a control response to the CLI.
func (q *Query) sendControlResponse(requestID, subtype string, responseData map[string]interface{}) {
	response := map[string]interface{}{
		"type": "control_response",
		"response": map[string]interface{}{
			"subtype":    subtype,
			"request_id": requestID,
		},
	}

	if subtype == "success" {
		response["response"].(map[string]interface{})["response"] = responseData
	} else {
		response["response"].(map[string]interface{})["error"] = responseData["error"]
	}

	_ = q.transport.Write(response)
}

func (q *Query) sendControlRequest(request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	if !q.isStreamingMode {
		return nil, fmt.Errorf("control requests require streaming mode")
	}

	// Generate unique request ID
	q.requestCounter++
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	requestID := fmt.Sprintf("req_%d_%s", q.requestCounter, hex.EncodeToString(randomBytes))

	// Create event channel for response
	ch := make(chan map[string]interface{}, 1)
	q.mu.Lock()
	q.pendingControlResponses[requestID] = ch
	q.mu.Unlock()

	// Build and send request
	controlRequest := map[string]interface{}{
		"type":       "control_request",
		"request_id": requestID,
		"request":    request,
	}

	if err := q.transport.Write(controlRequest); err != nil {
		q.mu.Lock()
		delete(q.pendingControlResponses, requestID)
		q.mu.Unlock()
		return nil, err
	}

	// Wait for response with timeout
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	select {
	case <-ctx.Done():
		q.mu.Lock()
		delete(q.pendingControlResponses, requestID)
		delete(q.pendingControlResults, requestID)
		q.mu.Unlock()
		return nil, fmt.Errorf("control request timeout: %s", request["subtype"])
	case <-ch:
		// Response received, now read the result
		q.mu.Lock()
		result, ok := q.pendingControlResults[requestID]
		delete(q.pendingControlResponses, requestID)
		delete(q.pendingControlResults, requestID)
		q.mu.Unlock()

		if !ok {
			return nil, fmt.Errorf("no result for request %s", requestID)
		}

		// Check for error
		if err, ok := result.(error); ok {
			return nil, err
		}

		// Extract response data
		if resultMap, ok := result.(map[string]interface{}); ok {
			if responseData, ok := resultMap["response"].(map[string]interface{}); ok {
				return responseData, nil
			}
			return resultMap, nil
		}

		return nil, fmt.Errorf("invalid response format")
	}
}

// Close closes the query and transport.
func (q *Query) Close() error {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil
	}
	q.closed = true
	q.mu.Unlock()

	// Signal goroutines to stop by closing the control channel
	// This unblocks readMessages which may be waiting on controlMsgChan
	select {
	case <-time.After(100 * time.Millisecond):
		// Give goroutines time to exit gracefully
	default:
	}

	// Wait for readMessages goroutine to finish
	q.wg.Wait()

	return q.transport.Close()
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func parsePermissionSuggestion(m map[string]interface{}) PermissionSuggestion {
	s := PermissionSuggestion{
		Type:        getString(m, "type"),
		ToolName:    getString(m, "toolName"),
		Behavior:    getString(m, "behavior"),
		Destination: getString(m, "destination"),
		Mode:        getString(m, "mode"),
	}

	if rulesRaw, ok := m["rules"].([]interface{}); ok {
		s.Rules = make([]PermissionRule, 0, len(rulesRaw))
		for _, rRaw := range rulesRaw {
			if r, ok := rRaw.(map[string]interface{}); ok {
				s.Rules = append(s.Rules, PermissionRule{
					ToolName: getString(r, "toolName"),
				})
			}
		}
	}

	return s
}

func permissionSuggestionToMap(p PermissionSuggestion) map[string]interface{} {
	m := map[string]interface{}{
		"type":        p.Type,
		"toolName":    p.ToolName,
		"behavior":    p.Behavior,
		"destination": p.Destination,
	}
	if p.Mode != "" {
		m["mode"] = p.Mode
	}
	if len(p.Rules) > 0 {
		rules := make([]map[string]interface{}, 0, len(p.Rules))
		for _, r := range p.Rules {
			rules = append(rules, map[string]interface{}{
				"toolName": r.ToolName,
			})
		}
		m["rules"] = rules
	}
	return m
}
