package claude

import (
	"context"
	"sync"
	"time"
)

// Client is the main client for interacting with Claude Code CLI.
type Client struct {
	transport      *Transport
	query          *Query
	options        *Options
	controlMsgChan chan map[string]interface{} // Channel for control messages
	msgChan        chan Message                // Channel for regular messages

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewClient creates a new Client instance.
func NewClient(options *Options) *Client {
	controlMsgChan := make(chan map[string]interface{}, 100)
	msgChan := make(chan Message, 100)

	transport := NewTransport(options)
	query := NewQuery(
		transport,
		true,           // Always streaming mode for Client
		60*time.Second, // Initialize timeout (60 seconds, matching Python SDK default)
		controlMsgChan,
		options.CanUseTool,
	)

	return &Client{
		transport:      transport,
		query:          query,
		options:        options,
		controlMsgChan: controlMsgChan,
		msgChan:        msgChan,
	}
}

// Connect connects to Claude Code CLI and initializes the control protocol.
func (c *Client) Connect(ctx context.Context) error {
	c.ctx, c.cancel = context.WithCancel(ctx)

	// Connect transport
	if err := c.transport.Connect(ctx); err != nil {
		return err
	}

	// Start message router first to ensure we can receive responses
	c.wg.Add(1)
	go c.processIncomingMessages()

	// Start query message reader to handle control messages BEFORE initializing
	// This is critical - the reader must be ready to receive responses
	if err := c.query.Start(); err != nil {
		return err
	}

	// Give goroutines and CLI process a moment to start up
	// This ensures message routing is ready and CLI is fully initialized before we send initialize
	// Python SDK doesn't have this delay, but we need it because CLI may take time to start
	select {
	case <-time.After(500 * time.Millisecond): // Increased from 200ms
	case <-ctx.Done():
		return ctx.Err()
	}

	// Initialize control protocol
	initResult, err := c.query.Initialize(c.options)
	if err != nil {
		return err
	}

	// Store initialization result for later use
	c.query.SetInitializationResult(initResult)

	return nil
}

// processIncomingMessages routes messages from transport to appropriate handlers.
func (c *Client) processIncomingMessages() {
	defer c.wg.Done()
	defer close(c.msgChan) // Close msgChan when done

	msgChan := c.transport.ReadMessages()
	errChan := c.transport.Errors()

	for {
		select {
		case <-c.ctx.Done():
			return
		case err, ok := <-errChan:
			if !ok {
				return
			}
			// Log error but continue
			_ = err
		case data, ok := <-msgChan:
			if !ok {
				return
			}

			msgType, _ := data["type"].(string)

			// Route control messages to Query
			if msgType == "control_response" || msgType == "control_request" {
				select {
				case c.controlMsgChan <- data:
				case <-c.ctx.Done():
					return
				}
				continue
			}

			// Parse and route regular messages
			msg := parseMessage(data)
			if msg != nil {
				select {
				case c.msgChan <- msg:
				case <-c.ctx.Done():
					return
				}
			}
		}
	}
}

// ReceiveMessages returns a channel of messages from Claude Code.
func (c *Client) ReceiveMessages() <-chan Message {
	return c.msgChan
}

// SendMessage sends a user message to Claude Code.
func (c *Client) SendMessage(msg map[string]interface{}) error {
	return c.transport.Write(msg)
}

// Interrupt interrupts the current operation.
func (c *Client) Interrupt() error {
	return c.query.Interrupt()
}

// SetModel sets the model.
func (c *Client) SetModel(model string) error {
	return c.query.SetModel(model)
}

// SetPermissionMode sets the permission mode.
func (c *Client) SetPermissionMode(mode string) error {
	return c.query.SetPermissionMode(mode)
}

// SupportedModels returns the list of supported models.
func (c *Client) SupportedModels() ([]Model, error) {
	return c.query.SupportedModels()
}

// SupportedCommands returns the list of supported commands.
func (c *Client) SupportedCommands() ([]Command, error) {
	return c.query.SupportedCommands()
}

// RewindFiles rewinds tracked files to their state at a specific user message.
// Requires EnableFileCheckpointing to be true.
func (c *Client) RewindFiles(userMessageID string) error {
	return c.query.RewindFiles(userMessageID)
}

// GetServerInfo returns the initialization result including available commands and output styles.
func (c *Client) GetServerInfo() map[string]interface{} {
	return c.query.GetInitializationResult()
}

// Disconnect disconnects from Claude Code CLI.
func (c *Client) Disconnect() error {
	if c.cancel != nil {
		c.cancel()
	}

	// Close control message channel first to signal Query.readMessages to exit
	close(c.controlMsgChan)

	c.wg.Wait()

	if c.query != nil {
		_ = c.query.Close()
	}

	return nil
}

// parseMessage parses a raw message into a typed Message.
func parseMessage(data map[string]interface{}) Message {
	msgType, ok := data["type"].(string)
	if !ok {
		return nil
	}

	switch msgType {
	case "assistant":
		return parseAssistantMessage(data)
	case "result":
		return parseResultMessage(data)
	case "system":
		return parseSystemMessage(data)
	case "stream_event":
		return parseStreamEvent(data)
	default:
		return nil
	}
}

func parseAssistantMessage(data map[string]interface{}) *AssistantMessage {
	msgData, ok := data["message"].(map[string]interface{})
	if !ok {
		return nil
	}

	contentRaw, ok := msgData["content"].([]interface{})
	if !ok {
		return nil
	}

	content := make([]ContentBlock, 0, len(contentRaw))
	for _, blockRaw := range contentRaw {
		blockMap, ok := blockRaw.(map[string]interface{})
		if !ok {
			continue
		}

		blockType, ok := blockMap["type"].(string)
		if !ok {
			continue
		}

		switch blockType {
		case "text":
			if text, ok := blockMap["text"].(string); ok {
				content = append(content, &TextBlock{Text: text})
			}
		case "thinking":
			thinking := ""
			signature := ""
			if t, ok := blockMap["thinking"].(string); ok {
				thinking = t
			}
			if s, ok := blockMap["signature"].(string); ok {
				signature = s
			}
			content = append(content, &ThinkingBlock{
				Thinking:  thinking,
				Signature: signature,
			})
		case "tool_use":
			id, _ := blockMap["id"].(string)
			name, _ := blockMap["name"].(string)
			input, _ := blockMap["input"].(map[string]interface{})
			content = append(content, &ToolUseBlock{
				ID:    id,
				Name:  name,
				Input: input,
			})
		case "tool_result":
			toolUseID, _ := blockMap["tool_use_id"].(string)
			contentVal := blockMap["content"]
			isError, _ := blockMap["is_error"].(bool)
			content = append(content, &ToolResultBlock{
				ToolUseID: toolUseID,
				Content:   contentVal,
				IsError:   isError,
			})
		}
	}

	model, _ := msgData["model"].(string)
	var parentToolUseID *string
	if pid, ok := data["parent_tool_use_id"].(string); ok && pid != "" {
		parentToolUseID = &pid
	}

	return &AssistantMessage{
		Content:         content,
		Model:           model,
		ParentToolUseID: parentToolUseID,
	}
}

func parseResultMessage(data map[string]interface{}) *ResultMessage {
	subtype, _ := data["subtype"].(string)
	durationMs, _ := data["duration_ms"].(float64)
	durationAPIMs, _ := data["duration_api_ms"].(float64)
	isError, _ := data["is_error"].(bool)
	numTurns, _ := data["num_turns"].(float64)
	sessionID, _ := data["session_id"].(string)

	var totalCostUSD *float64
	if cost, ok := data["total_cost_usd"].(float64); ok {
		totalCostUSD = &cost
	}

	usage, _ := data["usage"].(map[string]interface{})
	result, _ := data["result"].(map[string]interface{})
	structuredOutput, _ := data["structured_output"].(map[string]interface{})

	errors := []string{}
	if errorsRaw, ok := data["errors"].([]interface{}); ok {
		for _, e := range errorsRaw {
			if errStr, ok := e.(string); ok {
				errors = append(errors, errStr)
			}
		}
	}

	return &ResultMessage{
		Subtype:          subtype,
		DurationMs:       int64(durationMs),
		DurationAPIMs:    int64(durationAPIMs),
		IsError:          isError,
		NumTurns:         int(numTurns),
		SessionID:        sessionID,
		TotalCostUSD:     totalCostUSD,
		Usage:            usage,
		Result:           result,
		StructuredOutput: structuredOutput,
		Errors:           errors,
	}
}

func parseSystemMessage(data map[string]interface{}) *SystemMessage {
	subtype, _ := data["subtype"].(string)
	dataVal, _ := data["data"].(map[string]interface{})
	return &SystemMessage{
		Subtype: subtype,
		Data:    dataVal,
	}
}

func parseStreamEvent(data map[string]interface{}) *StreamEvent {
	uuid, _ := data["uuid"].(string)
	sessionID, _ := data["session_id"].(string)
	event, _ := data["event"].(map[string]interface{})
	var parentToolUseID *string
	if pid, ok := data["parent_tool_use_id"].(string); ok && pid != "" {
		parentToolUseID = &pid
	}
	return &StreamEvent{
		UUID:            uuid,
		SessionID:       sessionID,
		Event:           event,
		ParentToolUseID: parentToolUseID,
	}
}
