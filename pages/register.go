package pages

import (
	"forum/database"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

func HashPassword(password string) (string, error) {
	// Convert string to byte slice. Use DefaultCost (10) or set explicitly (e.g., 12-14)
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmp, err := template.ParseFiles("templates/register.html", "templates/nav.html")
		if err != nil {
			log.Println("Template parse error:", err)
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}

		data := struct {
			Error    string
			LoggedIn bool
		}{
			Error:    r.URL.Query().Get("error"),
			LoggedIn: false,
		}

		if err := tmp.Execute(w, data); err != nil {
			log.Println("Template execute error:", err)
			return
		}
		return
	} else {

		username := strings.TrimSpace(r.FormValue("username"))
		email := strings.TrimSpace(r.FormValue("email"))

		if email == "" || !emailRegex.MatchString(email) {
			http.Redirect(w, r, "/register?error=Please+provide+a+valid+email+address", http.StatusSeeOther)
			return
		}

		if err := database.CheckUser(username, email); err != nil {
			http.Redirect(w, r, "/register?error=Invalid+username+or+password", http.StatusSeeOther)
			return
		}
		if username == "" || email == "" || r.FormValue("password") == "" {
			http.Redirect(w, r, "/register?error=Please+fill+in+all+fields", http.StatusSeeOther)
			return
		}
		password, err := HashPassword(r.FormValue("password"))
		if err != nil {
			log.Println("Hash password error:", err)
			http.Redirect(w, r, "/register?error=Something+went+wrong,+please+try+again+:+very+long+password", http.StatusSeeOther)
			return
		}
		if err = database.CreateUser(database.User{Username: username, Email: email, Password: password}); err != nil {
			log.Println("Create user error:", err)
			http.Redirect(w, r, "/register?error=Something+went+wrong,+please+try+again", http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
}
