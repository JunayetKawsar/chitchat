package ws

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHubAndWebSocketPairing(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ServeWs(hub, w, r)
	}))
	defer s.Close()

	wsURL := "ws" + strings.TrimPrefix(s.URL, "http")

	// Connect client 1
	ws1, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial 1 failed: %v", err)
	}
	defer ws1.Close()

	// Connect client 2
	ws2, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial 2 failed: %v", err)
	}
	defer ws2.Close()

	// Both should receive matched message
	_ = ws1.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg1, err := ws1.ReadMessage()
	if err != nil {
		t.Fatalf("client 1 read failed: %v", err)
	}

	var data map[string]any
	if err := json.Unmarshal(msg1, &data); err != nil {
		t.Fatalf("failed to unmarshal match msg: %v", err)
	}
	if data["type"] != "matched" {
		t.Errorf("expected matched type, got %v", data["type"])
	}
}
