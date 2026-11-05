package ws

import (
	"encoding/json"
	"forum/database"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
	maxContentSize = 4000
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		return strings.EqualFold(strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://"), r.Host)
	},
}

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID string
}

type incomingMessage struct {
	Type    string `json:"type"`
	To      string `json:"to"`
	Content string `json:"content"`
}

func Handler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		userID, valid := database.ValidateSession(cookie.Value)
		if !valid {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		client := &Client{hub: hub, conn: conn, send: make(chan []byte, 32), userID: userID}
		hub.register <- client
		go client.writePump()
		client.readPump()
	}
}

func (client *Client) readPump() {
	defer func() {
		client.hub.unregister <- client
		_ = client.conn.Close()
	}()
	client.conn.SetReadLimit(maxMessageSize)
	_ = client.conn.SetReadDeadline(time.Now().Add(pongWait))
	client.conn.SetPongHandler(func(string) error {
		return client.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, payload, err := client.conn.ReadMessage()
		if err != nil {
			break
		}
		var incoming incomingMessage
		if err := json.Unmarshal(payload, &incoming); err != nil {
			client.sendError("invalid message")
			continue
		}
		if incoming.Type != "message" {
			client.sendError("unsupported message type")
			continue
		}
		incoming.Content = strings.TrimSpace(incoming.Content)
		if incoming.To == "" || incoming.To == client.userID || incoming.Content == "" || len(incoming.Content) > maxContentSize {
			client.sendError("message recipient or content is invalid")
			continue
		}
		if _, err := database.GetUserByUUID(incoming.To); err != nil {
			client.sendError("recipient not found")
			continue
		}
		if !client.hub.IsOnline(incoming.To) {
			client.sendError("this user is offline, you can only message online users")
			continue
		} 

		message, err := database.SaveMessage(client.userID, incoming.To, incoming.Content)
		if err != nil {
			log.Println("save chat message:", err)
			client.sendError("could not save message")
			continue
		}
		encoded, err := json.Marshal(struct {
			Type string `json:"type"`
			database.Message
		}{Type: "message", Message: *message})
		if err == nil {
			client.hub.BroadcastToUsers([]string{client.userID, incoming.To}, encoded)
		}
	}
}

func (client *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = client.conn.Close()
	}()
	for {
		select {
		case message, ok := <-client.send:
			_ = client.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = client.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = client.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (client *Client) sendError(message string) {
	payload, err := json.Marshal(struct {
		Type  string `json:"type"`
		Error string `json:"error"`
	}{Type: "error", Error: message})
	if err == nil {
		client.hub.BroadcastToUsers([]string{client.userID}, payload)
	}
}
