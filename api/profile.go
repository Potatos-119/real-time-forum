package api

import (
	"encoding/json"
	"forum/database"
	"forum/middleware"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type profileResponse struct {
	Username   string          `json:"username"`
	Posts      []database.Post `json:"posts"`
	LikedPosts []database.Post `json:"likedPosts"`
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	username, err := database.GetUsernameByUUID(userID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	posts, err := database.GetPostsByUser(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load your posts")
		return
	}
	likedPosts, err := database.GetLikedPostsByUser(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load liked posts")
		return
	}
	if posts == nil {
		posts = []database.Post{}
	}
	if likedPosts == nil {
		likedPosts = []database.Post{}
	}
	writeJSON(w, http.StatusOK, profileResponse{Username: username, Posts: posts, LikedPosts: likedPosts})
}

func UpdateProfileUsernameHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	request.Username = strings.TrimSpace(request.Username)
	if !usernameRegex.MatchString(request.Username) {
		writeError(w, http.StatusBadRequest, "username must be 3 to 30 letters, numbers, dots, dashes or underscores, and start with a letter or number")
		return
	}
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	// changing only upper/lower case of your own name is fine, taking someone else's is not
	current, _ := database.GetUsernameByUUID(userID)
	if !strings.EqualFold(current, request.Username) && database.CheckUser(request.Username, "") != nil {
		writeError(w, http.StatusConflict, "that username is already taken")
		return
	}
	if err := database.UpdateUsername(userID, request.Username); err != nil {
		writeError(w, http.StatusConflict, "that username is already taken")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": request.Username})
}

func UpdateProfilePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	request.CurrentPassword = strings.TrimSpace(request.CurrentPassword)
	request.NewPassword = strings.TrimSpace(request.NewPassword)
	if request.CurrentPassword == "" {
		writeError(w, http.StatusBadRequest, "please enter your current password")
		return
	}
	if problem := checkPassword(request.NewPassword); problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	user, err := database.GetUserByUUID(userID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	// 400 and not 401, because the frontend logs the user out on any 401
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.CurrentPassword)) != nil {
		writeError(w, http.StatusBadRequest, "current password is incorrect")
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	if err := database.UpdatePassword(userID, string(hashed)); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "password updated"})
}
