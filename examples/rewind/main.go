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
	options := &claude.Options{
		EnableFileCheckpointing: true,
		AllowedTools:            []string{"Read", "Write", "Bash"},
		ExtraArgs:               map[string]string{"replay-user-messages": ""}, // To receive UserMessage with UUID
		Cwd:                     "/tmp/test-project",
	}

	client := claude.NewClient(options)

	if err := client.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	var checkpointID string

	// Phase 1: Make some changes
	fmt.Println("Phase 1: Making file changes")
	if err := client.SendMessage(map[string]interface{}{
		"type": "user",
		"content": []map[string]interface{}{{
			"type": "text",
			"text": "Create a file called hello.txt with content 'Hello, World!'",
		}},
	}); err != nil {
		log.Fatal(err)
	}

	// Receive messages and save checkpoint
	for msg := range client.ReceiveMessages() {
		switch m := msg.(type) {
		case *claude.UserMessage:
			if m.UUID != "" {
				checkpointID = m.UUID
				fmt.Printf("Saved checkpoint ID: %s\n", checkpointID)
			}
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

	// Phase 2: Make more changes
	fmt.Println("\nPhase 2: Making more changes")
	if err := client.SendMessage(map[string]interface{}{
		"type": "user",
		"content": []map[string]interface{}{{
			"type": "text",
			"text": "Append 'Goodbye!' to hello.txt",
		}},
	}); err != nil {
		log.Fatal(err)
	}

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

	// Phase 3: Rewind to checkpoint
	if checkpointID != "" {
		fmt.Printf("\nPhase 3: Rewinding to checkpoint %s\n", checkpointID)
		if err := client.RewindFiles(checkpointID); err != nil {
			log.Printf("Rewind failed: %v", err)
		} else {
			fmt.Println("Rewind successful!")
		}
	}
}
