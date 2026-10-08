package routes

import (
	"fmt"
	"forum/api"
	"forum/middleware"
	"forum/pages"
	"forum/ws"
	"log"
	"net/http"
)

func Route(hub *ws.Hub) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "static/index.html")
	})
	http.HandleFunc("/feed", pages.FeedHandler)
	http.HandleFunc("/post", pages.PostHandler)

	http.HandleFunc("/register", pages.RegisterHandler)
	http.HandleFunc("/login", pages.LoginHandler)
	http.HandleFunc("/chat", middleware.RequireAuth(pages.ChatHandler))
	http.HandleFunc("/createpost", middleware.RequireAuth(pages.CreatePostHandler))
	http.HandleFunc("/logout", middleware.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(middleware.UserIDKey).(string)
		hub.DisconnectUser(userID)
		pages.LogoutHandler(w, r)
	}))
	http.HandleFunc("/profile", middleware.RequireAuth(pages.ProfileHandler))
	http.HandleFunc("/profile/username", middleware.RequireAuth(pages.UpdateUsernameHandler))
	http.HandleFunc("/profile/password", middleware.RequireAuth(pages.UpdatePasswordHandler))

	http.HandleFunc("/api/register", api.RegisterHandler)
	http.HandleFunc("/api/login", api.LoginHandler)
	http.HandleFunc("/api/logout", api.LogoutHandler(hub))
	http.HandleFunc("/api/me", middleware.RequireAuthAPI(api.MeHandler))
	http.HandleFunc("/api/categories", middleware.RequireAuthAPI(api.CategoriesHandler))
	http.HandleFunc("/api/posts", middleware.RequireAuthAPI(api.PostsHandler))
	http.HandleFunc("/api/posts/{id}/comments", middleware.RequireAuthAPI(api.CommentsHandler))
	http.HandleFunc("/api/posts/{id}", middleware.RequireAuthAPI(api.PostHandler))
	http.HandleFunc("/api/users", api.UsersHandler(hub))
	http.HandleFunc("/api/messages", middleware.RequireAuthAPI(api.MessagesHandler))
	http.HandleFunc("/ws", ws.Handler(hub))

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	fmt.Println("Server starting on http://localhost:8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
