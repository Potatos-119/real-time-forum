package pages

import (
	"forum/database"
	"forum/middleware"
	"html/template"
	"net/http"
)

func ChatHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	username, err := database.GetUsernameByUUID(userID)
	if err != nil {
		http.Error(w, "could not load chat", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/chat.html", "templates/nav.html")
	if err != nil {
		http.Error(w, "could not load chat", http.StatusInternalServerError)
		return
	}

	data := struct {
		LoggedIn bool
		Username string
	}{LoggedIn: true, Username: username}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "could not render chat", http.StatusInternalServerError)
	}
}
