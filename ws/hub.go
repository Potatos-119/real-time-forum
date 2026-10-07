package ws

import (
	"encoding/json"
	"sync"
)

type Hub struct {
	register   chan *Client
	unregister chan *Client
	disconnect chan string
	broadcast  chan outboundMessage

	mu      sync.RWMutex
	clients map[string]map[*Client]bool
}

type outboundMessage struct {
	userIDs []string
	payload []byte
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *Client, 32),
		unregister: make(chan *Client, 32),
		disconnect: make(chan string, 32),
		broadcast:  make(chan outboundMessage, 128),
		clients:    make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		case userID := <-h.disconnect:
			h.disconnectUser(userID)
		case message := <-h.broadcast:
			h.sendToUsers(message.userIDs, message.payload)
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	wasOnline := len(h.clients[client.userID]) > 0
	if h.clients[client.userID] == nil {
		h.clients[client.userID] = make(map[*Client]bool)
	}
	h.clients[client.userID][client] = true
	h.mu.Unlock()

	if !wasOnline {
		h.publishPresence(client.userID, true)
	}
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	connections := h.clients[client.userID]
	if _, exists := connections[client]; !exists {
		h.mu.Unlock()
		return
	}
	delete(connections, client)
	close(client.send)
	wasLast := len(connections) == 0
	if wasLast {
		delete(h.clients, client.userID)
	}
	h.mu.Unlock()

	if wasLast {
		h.publishPresence(client.userID, false)
	}
}

func (h *Hub) disconnectUser(userID string) {
	h.mu.Lock()
	connections := h.clients[userID]
	if len(connections) == 0 {
		h.mu.Unlock()
		return
	}
	for client := range connections {
		delete(connections, client)
		close(client.send)
	}
	delete(h.clients, userID)
	h.mu.Unlock()
	h.publishPresence(userID, false)
}

func (h *Hub) publishPresence(userID string, online bool) {
	payload, err := json.Marshal(struct {
		Type   string `json:"type"`
		UserID string `json:"userId"`
		Online bool   `json:"online"`
	}{Type: "presence", UserID: userID, Online: online})
	if err == nil {
		h.sendToUsers(nil, payload)
	}
}

func (h *Hub) sendToUsers(userIDs []string, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if userIDs == nil {
		for _, connections := range h.clients {
			for client := range connections {
				select {
				case client.send <- payload:
				default:
				}
			}
		}
		return
	}
	for _, userID := range userIDs {
		for client := range h.clients[userID] {
			select {
			case client.send <- payload:
			default:
			}
		}
	}
}

func (h *Hub) BroadcastToUsers(userIDs []string, payload []byte) {
	h.broadcast <- outboundMessage{userIDs: userIDs, payload: payload}
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

func (h *Hub) DisconnectUser(userID string) {
	h.disconnect <- userID
}
