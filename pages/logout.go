package pages

import (
	"forum/database"
	"net/http"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	
	if err == nil {
		database.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true, 
		MaxAge:   -1,   
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}