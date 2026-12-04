package realtime

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	Conn   *websocket.Conn
	PollID string
	sendMu sync.Mutex
}

func (c *Client) Send(message []byte) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	return c.Conn.WriteMessage(websocket.TextMessage, message)
}

func (c *Client) SendJSON(value any) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	return c.Conn.WriteJSON(value)
}

func (c *Client) Close() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.Conn.Close()
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.clients[client.PollID] == nil {
		h.clients[client.PollID] = make(map[*Client]bool)
	}

	h.clients[client.PollID][client] = true
}

func (h *Hub) Remove(client *Client) {
	h.mu.Lock()

	if pollClients, exists := h.clients[client.PollID]; exists {
		delete(pollClients, client)

		if len(pollClients) == 0 {
			delete(h.clients, client.PollID)
		}
	}

	h.mu.Unlock()

	client.Close()
}

func (h *Hub) Broadcast(pollID string, message []byte) {
	h.mu.RLock()

	clients := make([]*Client, 0, len(h.clients[pollID]))

	for client := range h.clients[pollID] {
		clients = append(clients, client)
	}

	h.mu.RUnlock()

	for _, client := range clients {
		if err := client.Send(message); err != nil {
			go h.Remove(client)
		}
	}
}
