package pages

import (
	"forum/database"
	"html/template"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

func FeedHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := database.GetPosts()
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	categories, err := database.GetCategories()
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	query := r.URL.Query()
	filteredPosts := applyPostFiltersAndSorting(posts, query)

	data := struct {
		LoggedIn          bool
		Username          string
		Posts             []database.Post
		Categories        []database.Category
		UserFilter        string
		TitleFilter       string
		DescriptionFilter string
		CategoryFilter    string
		Sort              string
	}{
		Posts:             filteredPosts,
		Categories:        categories,
		UserFilter:        query.Get("user"),
		TitleFilter:       query.Get("title"),
		DescriptionFilter: query.Get("description"),
		CategoryFilter:    query.Get("category"),
		Sort:              query.Get("sort"),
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

	tmpl, err := template.ParseFiles("templates/feed.html", "templates/nav.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
	}
}

func applyPostFiltersAndSorting(posts []database.Post, query url.Values) []database.Post {
	userFilter := strings.TrimSpace(query.Get("user"))
	titleFilter := strings.TrimSpace(query.Get("title"))
	descriptionFilter := strings.TrimSpace(query.Get("description"))
	categoryFilter := strings.TrimSpace(query.Get("category"))
	sortMode := strings.ToLower(strings.TrimSpace(query.Get("sort")))

	userFilterLower := strings.ToLower(userFilter)
	titleFilterLower := strings.ToLower(titleFilter)
	descriptionFilterLower := strings.ToLower(descriptionFilter)
	categoryFilterLower := strings.ToLower(categoryFilter)

	filtered := make([]database.Post, 0, len(posts))
	for _, post := range posts {
		if userFilterLower != "" && !strings.Contains(strings.ToLower(post.Username), userFilterLower) {
			continue
		}
		if titleFilterLower != "" && !strings.Contains(strings.ToLower(post.Title), titleFilterLower) {
			continue
		}
		if descriptionFilterLower != "" && !strings.Contains(strings.ToLower(post.Content), descriptionFilterLower) {
			continue
		}
		if categoryFilterLower != "" {
			matchedCategory := false
			for _, category := range post.Categories {
				if strings.ToLower(category.Name) == categoryFilterLower {
					matchedCategory = true
					break
				}
			}
			if !matchedCategory {
				continue
			}
		}
		filtered = append(filtered, post)
	}

	switch sortMode {
	case "likes":
		sort.SliceStable(filtered, func(i, j int) bool {
			if filtered[i].Likes != filtered[j].Likes {
				return filtered[i].Likes > filtered[j].Likes
			}
			if filtered[i].CommentCount != filtered[j].CommentCount {
				return filtered[i].CommentCount > filtered[j].CommentCount
			}
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		})
	case "comments":
		sort.SliceStable(filtered, func(i, j int) bool {
			if filtered[i].CommentCount != filtered[j].CommentCount {
				return filtered[i].CommentCount > filtered[j].CommentCount
			}
			if filtered[i].Likes != filtered[j].Likes {
				return filtered[i].Likes > filtered[j].Likes
			}
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		})
	case "oldest":
		sort.SliceStable(filtered, func(i, j int) bool {
			return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
		})
	case "popular":
		sort.SliceStable(filtered, func(i, j int) bool {
			scoreI := filtered[i].Likes*2 + filtered[i].CommentCount
			scoreJ := filtered[j].Likes*2 + filtered[j].CommentCount
			if scoreI != scoreJ {
				return scoreI > scoreJ
			}
			if filtered[i].Likes != filtered[j].Likes {
				return filtered[i].Likes > filtered[j].Likes
			}
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		})
	case "newest", "":
		sort.SliceStable(filtered, func(i, j int) bool {
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		})
	default:
		sort.SliceStable(filtered, func(i, j int) bool {
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		})
	}

	return filtered
}
