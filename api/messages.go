package api

import (
	"forum/database"
	"forum/middleware"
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
