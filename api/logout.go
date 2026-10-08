package api

import (
	"forum/database"
	"forum/ws"
	"net/http"
)

func LogoutHandler(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		// no RequireAuthAPI here: logging out twice should still answer 200
		if cookie, err := r.Cookie("session_token"); err == nil {
			if userID, valid := database.ValidateSession(cookie.Value); valid {
				hub.DisconnectUser(userID)
			}
			database.DeleteSession(cookie.Value)
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			MaxAge:   -1,
		})

		writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
	}
}
