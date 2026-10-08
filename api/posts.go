package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"forum/database"
	"forum/middleware"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type createPostRequest struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	CategoryIDs []int  `json:"categoryIds"`
}

func CategoriesHandler(w http.ResponseWriter, r *http.Request) {
	categories, err := database.GetCategories()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	writeJSON(w, http.StatusOK, categories)
}

// GET lists the posts, POST creates one
func PostsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		posts, err := database.GetPosts()
		if err != nil {
			log.Println("get posts:", err)
			writeError(w, http.StatusInternalServerError, "could not load posts")
			return
		}
		writeJSON(w, http.StatusOK, posts)
	case http.MethodPost:
		createPost(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func createPost(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	var req createPostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" || req.Content == "" {
		writeError(w, http.StatusBadRequest, "title and content cannot be empty")
		return
	}

	categories, err := database.GetCategories()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create post")
		return
	}
	known := make(map[int]bool)
	for _, category := range categories {
		known[category.ID] = true
	}
	for _, id := range req.CategoryIDs {
		if !known[id] {
			writeError(w, http.StatusBadRequest, "unknown category")
			return
		}
	}

	postID, err := database.InsertPost(userID, req.Title, req.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create post")
		return
	}
	if err := database.InsertPostCategories(int(postID), req.CategoryIDs); err != nil {
		log.Println("insert post categories:", err)
		writeError(w, http.StatusInternalServerError, "could not create post")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]int64{"id": postID})
}

// one post with its comments
func PostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}

	post, err := database.GetPostByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		log.Println("get post:", err)
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}

	comments, err := database.GetCommentsByPostID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}
	post.CommentCount = len(comments)
	if post.Categories, err = database.GetCategoriesByPostID(id); err != nil {
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}
	reactions, err := database.GetPostReactionCounts(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}
	post.Likes = reactions[1]
	post.Dislikes = reactions[-1]

	writeJSON(w, http.StatusOK, map[string]any{"post": post, "comments": comments})
}
