package claude

import (
	"context"
	"fmt"
)

// QuerySimple sends a prompt and returns all messages until ResultMessage.
// This is a convenience function for simple one-shot queries.
//
// Example:
//
//	messages, err := claude.QuerySimple(ctx, "What is 2+2?", nil)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, msg := range messages {
//	    if m, ok := msg.(*claude.AssistantMessage); ok {
//	        // handle assistant message
//	    }
//	}
func QuerySimple(ctx context.Context, prompt string, options *Options) ([]Message, error) {
	if options == nil {
		options = &Options{}
	}

	client := NewClient(options)

	if err := client.Connect(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	defer client.Disconnect()

	// Send the prompt in the correct format for streaming JSON input
	// The CLI expects: {"type": "user", "message": {"role": "user", "content": "..."}, ...}
	if err := client.SendMessage(map[string]interface{}{
		"type":              "user",
		"message":           map[string]interface{}{"role": "user", "content": prompt},
		"parent_tool_use_id": nil,
		"session_id":        "default",
	}); err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	// Collect messages until ResultMessage
	var messages []Message
	for msg := range client.ReceiveMessages() {
		messages = append(messages, msg)
		if _, ok := msg.(*ResultMessage); ok {
			break
		}
	}

	return messages, nil
}
