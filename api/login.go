package api

import (
	"encoding/json"
	"forum/database"
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Identifier = strings.TrimSpace(req.Identifier)
	// passwords are trimmed when saved, so trim here too
	req.Password = strings.TrimSpace(req.Password)
	if strings.Contains(req.Identifier, "@") {
		req.Identifier = strings.ToLower(req.Identifier)
	}
	if req.Identifier == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "please fill in all fields")
		return
	}

	// same message for both cases so people can't check which usernames exist
	user, err := database.GetUserByIdentifier(req.Identifier)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	sessionToken, err := database.CreateSession(user.UUID)
	if err != nil {
		log.Println("create session:", err)
		writeError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   int(database.SessionDuration.Seconds()),
	})

	writeJSON(w, http.StatusOK, map[string]string{"id": user.UUID, "username": user.Username})
}
