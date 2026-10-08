package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"forum/database"
	"forum/middleware"
	"net/http"
	"strconv"
	"strings"
)

type createCommentRequest struct {
	Content string `json:"content"`
}

func CommentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || postID < 1 {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if _, err := database.GetPostByID(postID); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "post not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}

	var request createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	request.Content = strings.TrimSpace(request.Content)
	if request.Content == "" {
		writeError(w, http.StatusBadRequest, "comment cannot be empty")
		return
	}

	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	comment := &database.Comment{PostID: postID, UUID: userID, Content: request.Content}
	if err := database.AddComment(comment); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save comment")
		return
	}
	comment.Username, err = database.GetUsernameByUUID(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load comment")
		return
	}
	writeJSON(w, http.StatusCreated, comment)
}
