package database

import (
	"errors"
	"log"
	"time"
)

var ErrNotFound = errors.New("not found")

type Post struct {
	ID           int        `json:"id"`
	UUID         string     `json:"userId"`
	Title        string     `json:"title"`
	Content      string     `json:"content"`
	Username     string     `json:"username"`
	CreatedAt    time.Time  `json:"createdAt"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
	CommentCount int        `json:"commentCount"`
	Categories   []Category `json:"categories"`
}

func GetPosts() ([]Post, error) {
	rows, err := DB.Query(`
		SELECT posts.id, posts.UUID, posts.title, posts.content, users.username, posts.createdAt
		FROM posts
		JOIN users ON users.UUID = posts.UUID
		ORDER BY posts.createdAt DESC, posts.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := []Post{}
	for rows.Next() {
		var post Post

		if err := rows.Scan(&post.ID, &post.UUID, &post.Title, &post.Content, &post.Username, &post.CreatedAt); err != nil {
			return nil, err
		}

		reactionCounts, err := GetPostReactionCounts(post.ID)
		if err != nil {
			return nil, err
		}
		post.Likes = reactionCounts[1]
		post.Dislikes = reactionCounts[-1]

		commentCount, err := GetCommentCountByPostID(post.ID)
		if err != nil {
			return nil, err
		}
		post.CommentCount = commentCount

		categories, err := GetCategoriesByPostID(post.ID)
		if err != nil {
			return nil, err
		}
		post.Categories = categories

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func GetPostByID(postID int) (Post, error) {
	var post Post
	row := DB.QueryRow(`
        SELECT posts.id, posts.UUID, users.username, posts.title, posts.content, posts.createdAt
        FROM posts
        JOIN users ON users.UUID = posts.UUID
        WHERE posts.id = ?
    `, postID)

	err := row.Scan(&post.ID, &post.UUID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
	if err != nil {
		return post, err
	}

	return post, nil
}
func GetCategoriesByPostID(postID int) ([]Category, error) {
	rows, err := DB.Query(`
		SELECT categories.id, categories.name
		FROM post_categories
		JOIN categories ON categories.id = post_categories.categoryId
		WHERE post_categories.postId = ?
		ORDER BY categories.id
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []Category{}
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, rows.Err()
}

func DeletePost(postID int, ownerUUID string) error {
	result, err := DB.Exec(
		"DELETE FROM posts WHERE id = ? AND UUID = ?",
		postID, ownerUUID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func UpdatePost(postID int, ownerUUID, title, content string) error {
	result, err := DB.Exec(
		"UPDATE posts SET title = ?, content = ? WHERE id = ? AND UUID = ?",
		title, content, postID, ownerUUID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func InsertPost(uuid, title, content string) (int64, error) {
	res, err := DB.Exec(
		"INSERT INTO posts (UUID, title, content, createdAt) VALUES(?, ?, ?, ?)",
		uuid, title, content, time.Now(),
	)
	if err != nil {
		log.Printf("InsertPost Error: %v", err)
		return 0, err
	}

	postID, err := res.LastInsertId()
	if err != nil {
		log.Printf("InsertPost LastInsertId Error: %v", err)
		return 0, err
	}

	return postID, nil
}

func InsertPostCategories(postID int, categoryIDs []int) error {
	if len(categoryIDs) == 0 {
		return nil
	}

	stmt, err := DB.Prepare("INSERT OR IGNORE INTO post_categories (postId, categoryId) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, categoryID := range categoryIDs {
		if _, err := stmt.Exec(postID, categoryID); err != nil {
			return err
		}
	}

	return nil
}
