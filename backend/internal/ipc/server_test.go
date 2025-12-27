package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"net"
	"testing"
	"time"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/scanner"
)

func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.White)
		}
	}
	return img
}

func setupTestServer(t *testing.T) (*Server, func()) {
	img := createTestImage(1920, 1080)
	cap, err := capturer.NewFromImage(img)
	if err != nil {
		t.Fatalf("Failed to create capturer: %v", err)
	}

	cfg := scanner.DefaultConfig()
	cfg.EnablePreprocessing = false
	cfg.EnablePriceEnrich = false

	scan, err := scanner.New(cfg, cap)
	if err != nil {
		t.Fatalf("Failed to create scanner: %v", err)
	}

	serverCfg := DefaultConfig()
	serverCfg.SocketPath = "/tmp/ludoplex-test-" + time.Now().Format("20060102150405") + ".sock"

	server := New(serverCfg, scan)

	cleanup := func() {
		server.Stop()
		scan.Close()
	}

	return server, cleanup
}

func connectToServer(t *testing.T, socketPath string) net.Conn {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	return conn
}

func sendRequest(t *testing.T, conn net.Conn, req Request) Response {
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(append(data, '\n')); err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	return resp
}

func TestServer_StartStop(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	// Start server
	err := server.Start()
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	if !server.IsRunning() {
		t.Error("Server should be running")
	}

	// Stop server
	err = server.Stop()
	if err != nil {
		t.Errorf("Failed to stop server: %v", err)
	}

	if server.IsRunning() {
		t.Error("Server should not be running")
	}
}

func TestServer_Ping(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-1",
		Action: ActionPing,
	}

	resp := sendRequest(t, conn, req)

	if !resp.Success {
		t.Errorf("Ping should succeed: %v", resp.Error)
	}

	if resp.ID != "test-1" {
		t.Errorf("Response ID mismatch: got %s, want test-1", resp.ID)
	}

	// Check data contains version
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map data, got %T", resp.Data)
	}

	if _, ok := data["version"]; !ok {
		t.Error("Expected version in ping response")
	}

	t.Logf("Ping response: %+v", data)
}

func TestServer_Scan(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-2",
		Action: ActionScan,
		Params: map[string]interface{}{
			"region": "fullscreen",
		},
	}

	resp := sendRequest(t, conn, req)

	if !resp.Success {
		t.Errorf("Scan should succeed: %v", resp.Error)
	}

	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map data, got %T", resp.Data)
	}

	if data["region"] != "fullscreen" {
		t.Errorf("Expected region fullscreen, got %v", data["region"])
	}

	t.Logf("Scan response: region=%v, items=%v", data["region"], data["items"])
}

func TestServer_ScanReward(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-3",
		Action: ActionScanReward,
	}

	resp := sendRequest(t, conn, req)

	if !resp.Success {
		t.Errorf("ScanReward should succeed: %v", resp.Error)
	}
}

func TestServer_GetRegions(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-4",
		Action: ActionGetRegions,
	}

	resp := sendRequest(t, conn, req)

	if !resp.Success {
		t.Errorf("GetRegions should succeed: %v", resp.Error)
	}

	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map data, got %T", resp.Data)
	}

	regions, ok := data["regions"].([]interface{})
	if !ok {
		t.Fatalf("Expected regions array, got %T", data["regions"])
	}

	if len(regions) == 0 {
		t.Error("Expected non-empty regions list")
	}

	t.Logf("Available regions: %v", regions)
}

func TestServer_GetCacheStats(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-5",
		Action: ActionGetCacheStats,
	}

	resp := sendRequest(t, conn, req)

	if !resp.Success {
		t.Errorf("GetCacheStats should succeed: %v", resp.Error)
	}

	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map data, got %T", resp.Data)
	}

	if _, ok := data["item_count"]; !ok {
		t.Error("Expected item_count in cache stats")
	}

	t.Logf("Cache stats: %+v", data)
}

func TestServer_InvalidAction(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-6",
		Action: "invalid_action",
	}

	resp := sendRequest(t, conn, req)

	if resp.Success {
		t.Error("Invalid action should fail")
	}

	if resp.Error == nil {
		t.Error("Expected error info")
	}

	if resp.Error.Code != ErrCodeInvalidAction {
		t.Errorf("Expected error code %s, got %s", ErrCodeInvalidAction, resp.Error.Code)
	}
}
func TestServer_InvalidJSON(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()
	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	// Send invalid JSON
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	conn.Write([]byte("not valid json\n"))

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Success {
		t.Error("Invalid JSON should fail")
	}

	if resp.Error.Code != ErrCodeInvalidRequest {
		t.Errorf("Expected error code %s, got %s", ErrCodeInvalidRequest, resp.Error.Code)
	}
}

func TestServer_MultipleClients(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()
	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	// Connect multiple clients
	conn1 := connectToServer(t, server.SocketPath())
	defer conn1.Close()

	conn2 := connectToServer(t, server.SocketPath())
	defer conn2.Close()

	// Send requests from both clients
	req1 := Request{ID: "client1-1", Action: ActionPing}
	req2 := Request{ID: "client2-1", Action: ActionPing}

	resp1 := sendRequest(t, conn1, req1)
	resp2 := sendRequest(t, conn2, req2)

	if !resp1.Success || !resp2.Success {
		t.Error("Both clients should get successful responses")
	}

	if resp1.ID != "client1-1" || resp2.ID != "client2-1" {
		t.Error("Response IDs should match request IDs")
	}
}

func TestServer_Shutdown(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()
	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	conn := connectToServer(t, server.SocketPath())
	defer conn.Close()

	req := Request{
		ID:     "test-shutdown",
		Action: ActionShutdown,
	}

	resp := sendRequest(t, conn, req)

	if !resp.Success {
		t.Errorf("Shutdown should succeed: %v", resp.Error)
	}

	// Wait for server to stop
	time.Sleep(100 * time.Millisecond)

	if server.IsRunning() {
		t.Error("Server should be stopped after shutdown")
	}
}

func TestServer_ConcurrentRequests(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()
	if err := server.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	// Send concurrent requests
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			conn := connectToServer(t, server.SocketPath())
			defer conn.Close()

			req := Request{
				ID:     fmt.Sprintf("concurrent-%d", id),
				Action: ActionPing,
			}

			resp := sendRequest(t, conn, req)
			if !resp.Success {
				t.Errorf("Request %d failed: %v", id, resp.Error)
			}

			done <- true
		}(i)
	}

	// Wait for all requests
	for i := 0; i < 10; i++ {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("Timeout waiting for concurrent requests")
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.SocketPath == "" {
		t.Error("Expected non-empty socket path")
	}

	if cfg.RequestTimeout == 0 {
		t.Error("Expected non-zero request timeout")
	}

	t.Logf("Default config: socket=%s, timeout=%v", cfg.SocketPath, cfg.RequestTimeout)
}
