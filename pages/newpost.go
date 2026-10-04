package pages

import (
	"forum/database"
	"forum/middleware"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	userUUID := r.Context().Value(middleware.UserIDKey).(string)

	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("templates/createpost.html", "templates/nav.html")
		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			return
		}
		categories, err := database.GetCategories()
		if err != nil {
			http.Error(w, "Error loading categories", http.StatusInternalServerError)
			return
		}
		data := struct {
			LoggedIn   bool
			Username   string
			Categories []database.Category
			Error      string
		}{
			Categories: categories,
			Error:      r.URL.Query().Get("error"),
		}
		cookie, err := r.Cookie("session_token")
		if err == nil {
			userID, valid := database.ValidateSession(cookie.Value)
			if valid {
				username, err := database.GetUsernameByUUID(userID)
				if err == nil {
					data.LoggedIn = true
					data.Username = username
				}
			}
		}
		tmpl.Execute(w, data)
		return
	}
	if r.Method == http.MethodPost {
		title := strings.TrimSpace(r.FormValue("title"))
		content := strings.TrimSpace(r.FormValue("content"))
		selectedCategoryIDs := make([]int, 0)

		for _, rawID := range r.Form["categories"] {
			categoryID, err := strconv.Atoi(strings.TrimSpace(rawID))
			if err == nil && categoryID > 0 {
				selectedCategoryIDs = append(selectedCategoryIDs, categoryID)
			}
		}

		if title == "" || content == "" {
			http.Redirect(w, r, "/createpost?error=Title+or+content+cannot+be+empty", http.StatusSeeOther)
			return
		}
		postID, err := database.InsertPost(userUUID, title, content)
		if err != nil {
			http.Redirect(w, r, "/createpost?error=Something+went+wrong", http.StatusSeeOther)
			return
		}
		if err := database.InsertPostCategories(int(postID), selectedCategoryIDs); err != nil {
			http.Redirect(w, r, "/createpost?error=Something+went+wrong", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
