package pages

import (
	"forum/database"
	"html/template"
	"net/http"
	"net/url"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	posts, err := database.GetPosts()
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	filteredPosts := applyPostFiltersAndSorting(posts, r.URL.Query())
	categories, err := database.GetCategories()
	if err != nil {
		http.Error(w, "500 Internal Server Error 'Categories'", http.StatusInternalServerError)
		return
	}

	query := r.URL.Query()
	feedQuery := url.Values{}
	for _, key := range []string{"user", "title", "description", "category", "sort"} {
		if values := query[key]; len(values) > 0 && values[0] != "" {
			feedQuery.Set(key, values[0])
		}
	}
	feedQueryString := feedQuery.Encode()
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
		FeedQuery         string
	}{
		Posts:             filteredPosts,
		Categories:        categories,
		UserFilter:        query.Get("user"),
		TitleFilter:       query.Get("title"),
		DescriptionFilter: query.Get("description"),
		CategoryFilter:    query.Get("category"),
		Sort:              query.Get("sort"),
		FeedQuery:         feedQueryString,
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

	tmp, err := template.ParseFiles("templates/homepage.html", "templates/nav.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmp.Execute(w, data)
}
