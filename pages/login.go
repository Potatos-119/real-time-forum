package pages

import (
	"forum/database"
	"html/template"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		tmpl, err := template.ParseFiles("templates/login.html", "templates/nav.html")
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		data := struct {
			Error    string
			LoggedIn bool
		}{
			Error:    r.URL.Query().Get("error"),
			LoggedIn: false,
		}

		if err := tmpl.Execute(w, data); err != nil {
			log.Println("Template execute error:", err)
			return
		}

	case http.MethodPost:
		username := r.FormValue("username")
		password := r.FormValue("password")
		if username == "" || password == "" {
			http.Redirect(w, r, "/register?error=Please+fill+in+all+fields", http.StatusSeeOther)
			return
		}
		user, err := database.GetUserByUsername(username)
		if err != nil {
			http.Redirect(w, r, "/login?error=Invalid+username+or+password", http.StatusSeeOther)
			return
		}

		err = bcrypt.CompareHashAndPassword(
			[]byte(user.Password),
			[]byte(password),
		)
		if err != nil {
			http.Redirect(w, r, "/login?error=Invalid+username+or+password", http.StatusSeeOther)
			return
		}

		sessionToken, err := database.CreateSession(user.UUID)
		if err != nil {
			http.Redirect(w, r, "/login?error=Internal+Server+Error", http.StatusSeeOther)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   int(database.SessionDuration.Seconds()),
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
