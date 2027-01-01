package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for MVP / PWA pairing
	},
}

type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	isMatch  bool
	matchID  string
	peer     *Client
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
					// Put peer back in queue
					h.queue = append(h.queue, peer)
					peer.send <- []byte(`{"type":"peer_disconnected"}`)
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

func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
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

	c.conn.SetReadLimit(512 * 1024) // 512KB max message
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
				// Peer send buffer full or closed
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

			// Add queued messages if any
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
