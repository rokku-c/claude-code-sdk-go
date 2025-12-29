package claude

import (
	"io"
	"os"
	"testing"
	"time"
)

// Test timeout behavior
func TestQuery_Initialize_Timeout(t *testing.T) {
	transport := NewTransport(&Options{})
	// Mark as connected and create a dummy stdin
	transport.mu.Lock()
	transport.connected = true
	// Create a pipe for stdin - we'll discard writes
	r, w, _ := os.Pipe()
	transport.stdin = w
	// Close read end and start discarding writes
	go func() {
		io.Copy(io.Discard, r)
	}()
	transport.mu.Unlock()

	controlMsgChan := make(chan map[string]interface{}, 100)
	query := NewQuery(transport, true, 50*time.Millisecond, controlMsgChan, nil)

	// Start query message reader
	if err := query.Start(); err != nil {
		t.Fatalf("Failed to start query: %v", err)
	}

	// Try to send a control request directly - should timeout quickly
	// We'll test sendControlRequest directly since Initialize calls it
	request := map[string]interface{}{
		"subtype": "initialize",
		"hooks":   map[string]interface{}{},
	}

	start := time.Now()
	_, err := query.sendControlRequest(request, 50*time.Millisecond)
	duration := time.Since(start)

	if err == nil {
		t.Fatal("Expected timeout error, got nil")
	}

	if err.Error() != "control request timeout: initialize" {
		t.Errorf("Expected timeout error, got: %v", err)
	}

	// Should timeout quickly (around 50ms, allow some margin)
	if duration < 40*time.Millisecond || duration > 200*time.Millisecond {
		t.Errorf("Timeout duration unexpected: %v (expected ~50ms)", duration)
	}

	// Clean up
	query.mu.Lock()
	query.closed = true
	query.mu.Unlock()
	close(controlMsgChan)
}

// Test control response handling
func TestQuery_HandleControlResponse(t *testing.T) {
	transport := NewTransport(&Options{})
	transport.mu.Lock()
	transport.connected = true
	transport.mu.Unlock()

	controlMsgChan := make(chan map[string]interface{}, 100)
	query := NewQuery(transport, true, 1*time.Second, controlMsgChan, nil)

	// Start query message reader
	if err := query.Start(); err != nil {
		t.Fatalf("Failed to start query: %v", err)
	}

	// Manually register a pending request
	requestID := "test_req_123"
	ch := make(chan map[string]interface{}, 1)
	query.mu.Lock()
	query.pendingControlResponses[requestID] = ch
	query.mu.Unlock()

	// Send control response
	response := map[string]interface{}{
		"type": "control_response",
		"response": map[string]interface{}{
			"subtype":    "success",
			"request_id": requestID,
			"response": map[string]interface{}{
				"commands":     []interface{}{},
				"output_style": "default",
			},
		},
	}

	// Send to control message channel
	select {
	case controlMsgChan <- response:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Failed to send control response")
	}

	// Wait for response to be processed
	time.Sleep(100 * time.Millisecond)

	// Verify response was handled
	// Note: handleControlResponse stores result but doesn't remove from pendingControlResponses
	// until sendControlRequest reads it. So we check that result is stored and channel was signaled.
	query.mu.RLock()
	result, hasResult := query.pendingControlResults[requestID]
	query.mu.RUnlock()

	// Request ID should still be in pendingControlResponses (removed later by sendControlRequest)
	// But result should be stored
	if !hasResult {
		t.Error("Result should have been stored in pendingControlResults")
	}

	if result == nil {
		t.Error("Result should not be nil")
	}

	// Verify the result structure
	if resultMap, ok := result.(map[string]interface{}); ok {
		if response, ok := resultMap["response"].(map[string]interface{}); ok {
			if commands, ok := response["commands"].([]interface{}); !ok || len(commands) != 0 {
				t.Errorf("Expected empty commands, got %v", commands)
			}
		}
	}

	// Clean up
	query.mu.Lock()
	query.closed = true
	query.mu.Unlock()
	close(controlMsgChan)
}
