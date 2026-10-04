package pages

import (
	"forum/database"
	"forum/middleware"
	"html/template"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	userUUID := r.Context().Value(middleware.UserIDKey).(string)

	username, err := database.GetUsernameByUUID(userUUID)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	myPosts, err := database.GetPostsByUser(userUUID)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	likedPosts, err := database.GetLikedPostsByUser(userUUID)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := struct {
		LoggedIn   bool
		Username   string
		MyPosts    []database.Post
		LikedPosts []database.Post
		Error      string
		Success    string
	}{
		LoggedIn:   true,
		Username:   username,
		MyPosts:    myPosts,
		LikedPosts: likedPosts,
		Error:      r.URL.Query().Get("error"),
		Success:    r.URL.Query().Get("success"),
	}

	tmpl, err := template.ParseFiles("templates/profile.html", "templates/nav.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func UpdateUsernameHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	userUUID := r.Context().Value(middleware.UserIDKey).(string)

	newUsername := strings.TrimSpace(r.FormValue("new_username"))
	if newUsername == "" {
		http.Redirect(w, r, "/profile?error=Username+cannot+be+empty", http.StatusSeeOther)
		return
	}

	if err := database.UpdateUsername(userUUID, newUsername); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			http.Redirect(w, r, "/profile?error=That+username+is+already+taken", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/profile?error=Something+went+wrong", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/profile?success=Username+updated", http.StatusSeeOther)
}

func UpdatePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	userUUID := r.Context().Value(middleware.UserIDKey).(string)

	currentPassword := r.FormValue("current_password")
	newPassword := r.FormValue("new_password")

	if newPassword == "" {
		http.Redirect(w, r, "/profile?error=New+password+cannot+be+empty", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByUUID(userUUID)
	if err != nil {
		http.Redirect(w, r, "/profile?error=Something+went+wrong", http.StatusSeeOther)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
		http.Redirect(w, r, "/profile?error=Current+password+is+incorrect", http.StatusSeeOther)
		return
	}

	hashed, err := HashPassword(newPassword)
	if err != nil {
		http.Redirect(w, r, "/profile?error=Something+went+wrong", http.StatusSeeOther)
		return
	}

	if err := database.UpdatePassword(userUUID, hashed); err != nil {
		http.Redirect(w, r, "/profile?error=Something+went+wrong", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/profile?success=Password+updated", http.StatusSeeOther)
}
