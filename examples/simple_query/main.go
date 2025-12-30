package main

import (
	"context"
	"fmt"
	"log"

	"github.com/claude-code-sdk-go"
)

func main() {
	// Example 1: Simple query using QuerySimple
	ctx := context.Background()

	messages, err := claude.QuerySimple(ctx, "What is 2+2?", nil)
	if err != nil {
		log.Fatal(err)
	}

	for _, msg := range messages {
		switch m := msg.(type) {
		case *claude.AssistantMessage:
			for _, block := range m.Content {
				if tb, ok := block.(*claude.TextBlock); ok {
					fmt.Print(tb.Text)
				}
			}
		case *claude.ResultMessage:
			cost := 0.0
			if m.TotalCostUSD != nil {
				cost = *m.TotalCostUSD
			}
			fmt.Printf("\n[Done: %s, %d turns, cost: $%.4f]\n", m.Subtype, m.NumTurns, cost)
		}
	}
}
