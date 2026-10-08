package api

import (
	"forum/database"
	"forum/middleware"
	"net/http"
)

func MeHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	username, err := database.GetUsernameByUUID(userID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": userID, "username": username})
}
