package routes

import (
	"fmt"
	"forum/middleware"
	"forum/pages"
	"log"
	"net/http"
)

func Route() {
	http.HandleFunc("/", pages.HomeHandler)
	http.HandleFunc("/feed", pages.FeedHandler)
	http.HandleFunc("/post", pages.PostHandler)

	http.HandleFunc("/register", pages.RegisterHandler)
	http.HandleFunc("/login", pages.LoginHandler)
	http.HandleFunc("/createpost", middleware.RequireAuth(pages.CreatePostHandler))
	http.HandleFunc("/logout", middleware.RequireAuth(pages.LogoutHandler))
	http.HandleFunc("/profile", middleware.RequireAuth(pages.ProfileHandler))
	http.HandleFunc("/profile/username", middleware.RequireAuth(pages.UpdateUsernameHandler))
	http.HandleFunc("/profile/password", middleware.RequireAuth(pages.UpdatePasswordHandler))

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	fmt.Println("Server starting on http://localhost:8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
