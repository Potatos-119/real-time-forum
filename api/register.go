package api

import (
	"encoding/json"
	"forum/database"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

// usernames can't have "@" so they don't get mixed up with emails
var usernameRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{2,29}$`)

// letters in any language, with spaces, dashes and apostrophes inside (Al-Nooh, O'Brien)
var nameRegex = regexp.MustCompile(`^\p{L}[\p{L} '-]{1,39}$`)

// returns the problem with the password, or "" when it is fine
func checkPassword(password string) string {
	if password == "" {
		return "password can't be empty or only spaces"
	}
	if utf8.RuneCountInString(password) < 8 {
		return "password must be at least 8 characters"
	}
	// bcrypt max is 72 bytes
	if len(password) > 72 {
		return "password is too long"
	}
	hasLetter, hasDigit := false, false
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsControl(r):
			return "password contains invalid characters"
		}
	}
	if !hasLetter || !hasDigit {
		return "password must contain at least one letter and one number"
	}
	return ""
}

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
	req.Gender = strings.ToLower(strings.TrimSpace(req.Gender))
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" || req.Gender == "" || req.FirstName == "" || req.LastName == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "please fill in all fields")
		return
	}
	if !usernameRegex.MatchString(req.Username) {
		writeError(w, http.StatusBadRequest, "username must be 3 to 30 letters, numbers, dots, dashes or underscores, and start with a letter or number")
		return
	}
	if !nameRegex.MatchString(req.FirstName) || !nameRegex.MatchString(req.LastName) {
		writeError(w, http.StatusBadRequest, "first and last name must be 2 to 40 letters")
		return
	}
	if req.Gender != "male" && req.Gender != "female" {
		writeError(w, http.StatusBadRequest, "gender must be male or female")
		return
	}
	if !emailRegex.MatchString(req.Email) || len(req.Email) > 254 {
		writeError(w, http.StatusBadRequest, "please provide a valid email address")
		return
	}
	if req.Age < 1 || req.Age > 120 {
		writeError(w, http.StatusBadRequest, "please provide a valid age")
		return
	}
	if problem := checkPassword(req.Password); problem != "" {
		writeError(w, http.StatusBadRequest, problem)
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
