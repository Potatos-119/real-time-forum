package routes

import (
	"fmt"
	"forum/api"
	"forum/database"
	"forum/middleware"
	"forum/ws"
	"log"
	"net/http"
	"strconv"
)

func Route(hub *ws.Hub) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "static/index.html")
	})
	spaRedirect := func(route string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/#"+route, http.StatusSeeOther)
		}
	}
	http.HandleFunc("/feed", spaRedirect("/"))
	http.HandleFunc("/register", spaRedirect("/register"))
	http.HandleFunc("/login", spaRedirect("/login"))
	http.HandleFunc("/chat", spaRedirect("/chat"))
	http.HandleFunc("/createpost", spaRedirect("/new"))
	http.HandleFunc("/profile", spaRedirect("/profile"))
	http.HandleFunc("/profile/username", spaRedirect("/profile"))
	http.HandleFunc("/profile/password", spaRedirect("/profile"))
	http.HandleFunc("/post", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || id < 1 {
			http.Redirect(w, r, "/#/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/#/post/"+strconv.Itoa(id), http.StatusSeeOther)
	})
	http.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("session_token"); err == nil {
			if userID, valid := database.ValidateSession(cookie.Value); valid {
				hub.DisconnectUser(userID)
			}
			_ = database.DeleteSession(cookie.Value)
		}
		http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
		http.Redirect(w, r, "/#/login", http.StatusSeeOther)
	})

	http.HandleFunc("/api/register", api.RegisterHandler)
	http.HandleFunc("/api/login", api.LoginHandler)
	http.HandleFunc("/api/logout", api.LogoutHandler(hub))
	http.HandleFunc("/api/me", middleware.RequireAuthAPI(api.MeHandler))
	http.HandleFunc("/api/categories", middleware.RequireAuthAPI(api.CategoriesHandler))
	http.HandleFunc("/api/posts", middleware.RequireAuthAPI(api.PostsHandler))
	http.HandleFunc("/api/posts/{id}/comments", middleware.RequireAuthAPI(api.CommentsHandler))
	http.HandleFunc("/api/posts/{id}/reactions", middleware.RequireAuthAPI(api.PostReactionHandler))
	http.HandleFunc("/api/comments/{id}/reactions", middleware.RequireAuthAPI(api.CommentReactionHandler))
	http.HandleFunc("/api/posts/{id}", middleware.RequireAuthAPI(api.PostHandler))
	http.HandleFunc("/api/profile", middleware.RequireAuthAPI(api.ProfileHandler))
	http.HandleFunc("/api/profile/username", middleware.RequireAuthAPI(api.UpdateProfileUsernameHandler))
	http.HandleFunc("/api/profile/password", middleware.RequireAuthAPI(api.UpdateProfilePasswordHandler))
	http.HandleFunc("/api/users", api.UsersHandler(hub))
	http.HandleFunc("/api/messages", middleware.RequireAuthAPI(api.MessagesHandler))
	http.HandleFunc("/api/messages/read", middleware.RequireAuthAPI(api.MessagesReadHandler(hub)))
	http.HandleFunc("/ws", ws.Handler(hub))

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	fmt.Println("Server starting on http://localhost:8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
