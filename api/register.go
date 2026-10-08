package api

import (
	"encoding/json"
	"forum/database"
	"log"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

// no "@" allowed, so a username can never look like someone's email
var usernameRegex = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,30}$`)

type registerRequest struct {
	Username  string `json:"username"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Gender = strings.TrimSpace(req.Gender)
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)

	if req.Username == "" || req.Gender == "" || req.FirstName == "" || req.LastName == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "please fill in all fields")
		return
	}
	if !usernameRegex.MatchString(req.Username) {
		writeError(w, http.StatusBadRequest, "username must be 3 to 30 letters, numbers, dots, dashes or underscores")
		return
	}
	if !emailRegex.MatchString(req.Email) {
		writeError(w, http.StatusBadRequest, "please provide a valid email address")
		return
	}
	if req.Age < 1 || req.Age > 120 {
		writeError(w, http.StatusBadRequest, "please provide a valid age")
		return
	}
	// bcrypt cannot hash more than 72 bytes
	if len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, "password is too long")
		return
	}

	if err := database.CheckUser(req.Username, req.Email); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("hash password:", err)
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	err = database.CreateUser(database.User{
		Username:  req.Username,
		Age:       req.Age,
		Gender:    req.Gender,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  string(hashed),
	})
	if err != nil {
		log.Println("create user:", err)
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"message": "user created"})
}
