package main

import (
	"context"
	"fmt"
	"log"

	"github.com/claude-code-sdk-go"
)

func main() {
	ctx := context.Background()

	// Example: Using custom agents
	agents := map[string]claude.AgentDefinition{
		"code-reviewer": {
			Description: "Reviews code for bugs and style issues",
			Prompt:      "You are a code reviewer. Focus on finding bugs, style issues, and potential improvements.",
			Tools:       []string{"Read", "Bash"},
			Model:       "sonnet",
		},
		"document-writer": {
			Description: "Writes documentation",
			Prompt:      "You are a technical writer. Create clear, concise documentation.",
			Tools:       []string{"Read", "Write"},
			Model:       "haiku",
		},
	}

	maxTurns := 5
	options := &claude.Options{
		Agents:  agents,
		MaxTurns: &maxTurns,
		Cwd:     ".",
	}

	client := claude.NewClient(options)

	if err := client.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	// Get server info to see available agents
	info := client.GetServerInfo()
	fmt.Printf("Server info: %+v\n", info)

	// Send a message that could use an agent
	if err := client.SendMessage(map[string]interface{}{
		"type":              "user",
		"message":           map[string]interface{}{"role": "user", "content": "Review the main.go file for bugs"},
		"parent_tool_use_id": nil,
		"session_id":        "default",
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
			return
		}
	}
}
