package pages

import (
	"forum/database"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type commentView struct {
	database.Comment
	ReactionCounts map[int]int
	UserReaction   int
	UserReacted    bool
}

type postPageData struct {
	Post               database.Post
	Comments           []commentView
	PostReactionCounts map[int]int
	PostUserReaction   int
	PostUserReacted    bool
	LoggedIn           bool
	Username           string
	CurrentUserUUID    string
	IsOwner            bool
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		id, err = strconv.Atoi(r.FormValue("post_id"))
		if err != nil || id <= 0 {
			http.NotFound(w, r)
			return
		}
	}

	if r.Method == http.MethodPost {
		userUUID, ok := getUserUUID(w, r, true)
		if !ok {
			return
		}

		action := r.FormValue("action")
		switch action {
		case "comment":
			content := strings.TrimSpace(r.FormValue("comment_content"))
			if content == "" {
				http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
				return
			}

			comment := &database.Comment{PostID: id, UUID: userUUID, Content: content}
			if err := database.AddComment(comment); err != nil {
				http.Error(w, "Unable to save comment", http.StatusInternalServerError)
				return
			}
		case "react_post":
			reactionValue, err := strconv.Atoi(r.FormValue("reaction"))
			if err != nil || (reactionValue != 1 && reactionValue != -1) {
				http.Error(w, "Invalid reaction", http.StatusBadRequest)
				return
			}
			if err := database.AddOrUpdatePostReaction(&database.PostReaction{PostID: id, UUID: userUUID, Reaction: reactionValue}); err != nil {
				http.Error(w, "Unable to save reaction", http.StatusInternalServerError)
				return
			}
		case "react_comment":
			commentID, err := strconv.Atoi(r.FormValue("comment_id"))
			if err != nil || commentID <= 0 {
				http.Error(w, "Invalid comment", http.StatusBadRequest)
				return
			}

			reactionValue, err := strconv.Atoi(r.FormValue("reaction"))
			if err != nil || (reactionValue != 1 && reactionValue != -1) {
				http.Error(w, "Invalid reaction", http.StatusBadRequest)
				return
			}
			if err := database.AddOrUpdateCommentReaction(&database.CommentReaction{CommentID: commentID, UUID: userUUID, Reaction: reactionValue}); err != nil {
				http.Error(w, "Unable to save reaction", http.StatusInternalServerError)
				return
			}
		case "delete_post":
			if err := database.DeletePost(id, userUUID); err != nil {
				if err == database.ErrNotFound {
					http.Error(w, "You can only delete your own posts", http.StatusForbidden)
					return
				}
				http.Error(w, "Unable to delete post", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		default:
			http.Error(w, "Unsupported action", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/post?id="+strconv.Itoa(id), http.StatusSeeOther)
		return
	}

	post, err := database.GetPostByID(id)
	if err != nil {
		http.Error(w, "Unable to load post", http.StatusInternalServerError)
		return
	}

	comments, err := database.GetCommentsByPostID(id)
	if err != nil {
		http.Error(w, "Unable to load comments", http.StatusInternalServerError)
		return
	}

	postReactionCounts, err := database.GetPostReactionCounts(id)
	if err != nil {
		http.Error(w, "Unable to load post reactions", http.StatusInternalServerError)
		return
	}
	post.Categories, err = database.GetCategoriesByPostID(post.ID)
	userUUID, loggedIn := getUserUUID(w, r, false)
	username := ""
	postUserReaction := 0
	postUserReacted := false
	if loggedIn {
		username, err = database.GetUsernameByUUID(userUUID)
		if err != nil {
			http.Error(w, "Unable to load your username", http.StatusInternalServerError)
			return
		}
		postUserReaction, postUserReacted, err = database.GetUserPostReaction(id, userUUID)
		if err != nil {
			http.Error(w, "Unable to load your post reaction", http.StatusInternalServerError)
			return
		}
	}

	commentViews := make([]commentView, 0, len(comments))
	for i := len(comments) - 1; i >= 0; i-- {
		comment := comments[i]
		reactionCounts, err := database.GetCommentReactionCounts(comment.ID)
		if err != nil {
			http.Error(w, "Unable to load comment reactions", http.StatusInternalServerError)
			return
		}

		userReaction := 0
		userReacted := false
		if loggedIn {
			userReaction, userReacted, err = database.GetUserCommentReaction(comment.ID, userUUID)
			if err != nil {
				http.Error(w, "Unable to load your comment reactions", http.StatusInternalServerError)
				return
			}
		}

		commentViews = append(commentViews, commentView{
			Comment:        comment,
			ReactionCounts: reactionCounts,
			UserReaction:   userReaction,
			UserReacted:    userReacted,
		})
	}

	tpl, err := template.ParseFiles("templates/post.html", "templates/nav.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tpl.Execute(w, postPageData{
		Post:               post,
		Comments:           commentViews,
		PostReactionCounts: postReactionCounts,
		PostUserReaction:   postUserReaction,
		PostUserReacted:    postUserReacted,
		LoggedIn:           loggedIn,
		Username:           username,
		CurrentUserUUID:    userUUID,
		IsOwner:            loggedIn && post.UUID == userUUID,
	}); err != nil {
		log.Printf("PostHandler template execution failed: %v", err)
		http.Error(w, "Template render failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func getUserUUID(w http.ResponseWriter, r *http.Request, redirectToLogin bool) (string, bool) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if redirectToLogin {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
		return "", false
	}

	userUUID, valid := database.ValidateSession(cookie.Value)
	if !valid {
		http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", MaxAge: -1, Path: "/"})
		if redirectToLogin {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
		return "", false
	}

	return userUUID, true
}
