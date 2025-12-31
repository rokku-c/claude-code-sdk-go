package main

import (
	"context"
	"fmt"
	"log"

	"github.com/claude-code-sdk-go"
)

func main() {
	ctx := context.Background()

	// Example: File checkpointing and rewind
	// Note: File checkpointing requires the CLI to be configured with
	// --enable-file-checkpointing and --replay-user-messages flags
	options := &claude.Options{
		AllowedTools: []string{"Read", "Write"},
		Cwd:         ".",
	}

	client := claude.NewClient(options)

	if err := client.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	// Get server info
	_ = client.GetServerInfo()
	fmt.Printf("Connected to Claude CLI\n")

	// Send a request that creates a file
	if err := client.SendMessage(map[string]interface{}{
		"type":              "user",
		"message":           map[string]interface{}{"role": "user", "content": "Create a hello.txt file with content 'Hello, World!'"},
		"parent_tool_use_id": nil,
		"session_id":        "demo",
	}); err != nil {
		log.Fatal(err)
	}

	// Receive messages
	fmt.Println("\n--- Response ---")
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
			fmt.Println("\nNote: To use rewind functionality, enable file checkpointing with:")
			fmt.Println("  EnableFileCheckpointing: true")
			fmt.Println("  ExtraArgs: map[string]string{\"replay-user-messages\": \"\"}")
			return
		}
	}
}
