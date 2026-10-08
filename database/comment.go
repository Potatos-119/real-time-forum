package database

import (
	"time"
)

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"postId"`
	UUID      string    `json:"userId"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

func GetCommentsByPostID(postID int) ([]Comment, error) {
	rows, err := DB.Query(`
        SELECT comments.id, comments.postId, comments.UUID, COALESCE(users.username, comments.UUID), comments.content, comments.createdAt
        FROM comments
        LEFT JOIN users ON users.UUID = comments.UUID
        WHERE comments.postId = ?
        ORDER BY comments.createdAt ASC
    `, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := []Comment{}
	for rows.Next() {
		var c Comment
		err := rows.Scan(&c.ID, &c.PostID, &c.UUID, &c.Username, &c.Content, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func GetCommentByID(commentID int) (Comment, error) {
	var comment Comment
	err := DB.QueryRow(`
		SELECT comments.id, comments.postId, comments.UUID, COALESCE(users.username, comments.UUID), comments.content, comments.createdAt
		FROM comments
		LEFT JOIN users ON users.UUID = comments.UUID
		WHERE comments.id = ?
	`, commentID).Scan(&comment.ID, &comment.PostID, &comment.UUID, &comment.Username, &comment.Content, &comment.CreatedAt)
	return comment, err
}

func GetCommentCountByPostID(postID int) (int, error) {
	var count int
	err := DB.QueryRow(`
        SELECT COUNT(*)
        FROM comments
        WHERE postId = ?
    `, postID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func AddComment(c *Comment) error {
	result, err := DB.Exec(`
        INSERT INTO comments (postId, UUID, content, createdAt)
        VALUES (?, ?, ?, ?)
    `, c.PostID, c.UUID, c.Content, time.Now())
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = int(id)
	return nil
}
