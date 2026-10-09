package api

import (
	"encoding/json"
	"forum/database"
	"forum/middleware"
	"forum/ws"
	"net/http"
	"strconv"
)

func MessagesHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	withID := r.URL.Query().Get("with")
	if withID == "" || withID == userID {
		writeError(w, http.StatusBadRequest, "a different user id is required")
		return
	}
	if _, err := database.GetUserByUUID(withID); err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	var beforeID int64
	if before := r.URL.Query().Get("before"); before != "" {
		parsed, err := strconv.ParseInt(before, 10, 64)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "before must be a positive message id")
			return
		}
		beforeID = parsed
	}

	messages, err := database.GetMessages(userID, withID, beforeID, 10)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load messages")
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

// called when the user opens a conversation
func MessagesReadHandler(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		markMessagesRead(hub, w, r)
	}
}

func markMessagesRead(hub *ws.Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request struct {
		With string `json:"with"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if request.With == "" || request.With == userID {
		writeError(w, http.StatusBadRequest, "a different user id is required")
		return
	}
	if _, err := database.GetUserByUUID(request.With); err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	lastReadID, err := database.MarkMessagesRead(userID, request.With)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not mark messages as read")
		return
	}

	// let the sender know their messages were seen
	payload, err := json.Marshal(map[string]any{"type": "read", "by": userID, "lastReadId": lastReadID})
	if err == nil {
		hub.BroadcastToUsers([]string{request.With}, payload)
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "marked as read"})
}
