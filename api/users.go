package api

import (
	"encoding/json"
	"forum/database"
	"forum/middleware"
	"forum/ws"
	"net/http"
)

type chatUserResponse struct {
	ID            string  `json:"id"`
	Username      string  `json:"username"`
	Online        bool    `json:"online"`
	LastMessageAt *string `json:"lastMessageAt"`
	Unread        int     `json:"unread"`
	SeenID        int64   `json:"seenId"`
}

func UsersHandler(hub *ws.Hub) http.HandlerFunc {
	return middleware.RequireAuthAPI(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(middleware.UserIDKey).(string)
		users, err := database.GetChatUsers(userID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load users")
			return
		}

		response := make([]chatUserResponse, 0, len(users))
		for _, user := range users {
			response = append(response, chatUserResponse{
				ID:            user.UUID,
				Username:      user.Username,
				Online:        hub.IsOnline(user.UUID),
				LastMessageAt: user.LastMessageAt,
				Unread:        user.Unread,
				SeenID:        user.SeenID,
			})
		}
		writeJSON(w, http.StatusOK, response)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
