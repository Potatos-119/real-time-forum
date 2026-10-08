package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"forum/database"
	"forum/middleware"
	"net/http"
	"strconv"
)

type reactionRequest struct {
	Reaction int `json:"reaction"`
}

func PostReactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if _, err := database.GetPostByID(id); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "post not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}
	var request reactionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || (request.Reaction != 1 && request.Reaction != -1) {
		writeError(w, http.StatusBadRequest, "reaction must be 1 or -1")
		return
	}
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if err := database.AddOrUpdatePostReaction(&database.PostReaction{PostID: id, UUID: userID, Reaction: request.Reaction}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save reaction")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"reaction": request.Reaction})
}

func CommentReactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "comment not found")
		return
	}
	if _, err := database.GetCommentByID(id); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "comment not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load comment")
		return
	}
	var request reactionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || (request.Reaction != 1 && request.Reaction != -1) {
		writeError(w, http.StatusBadRequest, "reaction must be 1 or -1")
		return
	}
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if err := database.AddOrUpdateCommentReaction(&database.CommentReaction{CommentID: id, UUID: userID, Reaction: request.Reaction}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save reaction")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"reaction": request.Reaction})
}
