package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const maxFrameBytes = 8 * 1024

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for default ServeWs
	},
}

type Client struct {
	hub     *Hub
	conn    *websocket.Conn
	send    chan []byte
	isMatch bool
	matchID string
	peer    *Client
}

type Hub struct {
	mu         sync.Mutex
	clients    map[*Client]bool
	queue      []*Client
	matches    map[string][]*Client
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		queue:      make([]*Client, 0),
		matches:    make(map[string][]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.queue = append(h.queue, client)
			h.mu.Unlock()
			h.tryMatch()

		case client := <-h.unregister:
			h.mu.Lock()
			if h.clients[client] {
				delete(h.clients, client)
				close(client.send)
				h.removeFromQueue(client)
				if client.peer != nil {
					peer := client.peer
					peer.peer = nil
					peer.isMatch = false
					h.queue = append(h.queue, peer)
					select {
					case peer.send <- []byte(`{"type":"peer_disconnected"}`):
					default:
					}
					// Start matching again in a separate goroutine to avoid deadlock
					go func() {
						h.tryMatch()
					}()
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) removeFromQueue(target *Client) {
	newQ := make([]*Client, 0, len(h.queue))
	for _, c := range h.queue {
		if c != target {
			newQ = append(newQ, c)
		}
	}
	h.queue = newQ
}

func (h *Hub) tryMatch() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for len(h.queue) >= 2 {
		c1 := h.queue[0]
		c2 := h.queue[1]
		h.queue = h.queue[2:]

		matchID := "room_" + time.Now().Format("150405.000")
		c1.isMatch = true
		c1.matchID = matchID
		c1.peer = c2

		c2.isMatch = true
		c2.matchID = matchID
		c2.peer = c1

		matchMsg, _ := json.Marshal(map[string]any{"type": "matched", "room": matchID})
		c1.send <- matchMsg
		c2.send <- matchMsg
	}
}

// ServeWs upgrades the connection with open origin policy.
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	serveWsWithUpgrader(hub, upgrader, w, r)
}

// ServeWsWithOrigins upgrades the connection enforcing an origin allowlist.
func ServeWsWithOrigins(hub *Hub, allowedOrigins []string, w http.ResponseWriter, r *http.Request) {
	u := websocket.Upgrader{
		CheckOrigin: func(req *http.Request) bool {
			origin := req.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, allowed := range allowedOrigins {
				allowed = strings.TrimSpace(allowed)
				if allowed == "*" || allowed == origin {
					return true
				}
			}
			return false
		},
	}
	serveWsWithUpgrader(hub, u, w, r)
}

func serveWsWithUpgrader(hub *Hub, u websocket.Upgrader, w http.ResponseWriter, r *http.Request) {
	conn, err := u.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}

	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxFrameBytes)
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("ws error: %v", err)
			}
			break
		}

		// Relay message to peer if matched
		c.hub.mu.Lock()
		if c.isMatch && c.peer != nil {
			select {
			case c.peer.send <- message:
			default:
			}
		}
		c.hub.mu.Unlock()
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = w.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				_, _ = w.Write([]byte{'\n'})
				_, _ = w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
