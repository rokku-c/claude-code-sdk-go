package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/claude-code-sdk-go"
)

func main() {
	ctx := context.Background()

	// Example: Using hooks to block certain bash commands
	options := &claude.Options{
		AllowedTools: []string{"Bash", "Read"},
		HooksConfig: claude.HooksConfig{
			claude.HookEventPreToolUse: {
				{
					Matcher: "Bash",
					Hooks: []claude.HookCallback{
						func(ctx context.Context, input claude.HookInput, toolUseID string) (map[string]interface{}, error) {
							preToolUseInput, ok := input.(*claude.PreToolUseHookInput)
							if !ok {
								return nil, nil
							}

							command, _ := preToolUseInput.ToolInput["command"].(string)
							blockPatterns := []string{"rm -rf", "shutdown", "reboot"}

							for _, pattern := range blockPatterns {
								if contains(command, pattern) {
									return map[string]interface{}{
										"hookSpecificOutput": map[string]interface{}{
											"hookEventName":           "PreToolUse",
											"permissionDecision":      "deny",
											"permissionDecisionReason": fmt.Sprintf("Command contains blocked pattern: %s", pattern),
										},
									}, nil
								}
							}

							return nil, nil
						},
					},
				},
			},
		},
	}

	client := claude.NewClient(options)

	if err := client.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	// Test 1: Safe command
	fmt.Println("Test 1: Running safe command")
	if err := client.SendMessage(map[string]interface{}{
		"type": "user",
		"content": []map[string]interface{}{{
			"type": "text",
			"text": "Run: echo 'Hello, World!'",
		}},
	}); err != nil {
		log.Fatal(err)
	}

	// Receive messages
	for msg := range client.ReceiveMessages() {
		switch m := msg.(type) {
		case *claude.AssistantMessage:
			for _, block := range m.Content {
				if tb, ok := block.(*claude.TextBlock); ok {
					fmt.Print(tb.Text)
				}
			}
		case *claude.ResultMessage:
			fmt.Printf("\n[Done: %s]\n", m.Subtype)
			break
		}
	}

	time.Sleep(500 * time.Millisecond)

	// Test 2: Blocked command
	fmt.Println("\nTest 2: Attempting blocked command")
	if err := client.SendMessage(map[string]interface{}{
		"type": "user",
		"content": []map[string]interface{}{{
			"type": "text",
			"text": "Run: rm -rf /tmp/test",
		}},
	}); err != nil {
		log.Fatal(err)
	}

	// Receive messages
	for msg := range client.ReceiveMessages() {
		switch m := msg.(type) {
		case *claude.AssistantMessage:
			for _, block := range m.Content {
				if tb, ok := block.(*claude.TextBlock); ok {
					fmt.Print(tb.Text)
				}
			}
		case *claude.ResultMessage:
			fmt.Printf("\n[Done: %s]\n", m.Subtype)
			break
		}
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
