package database

import "database/sql"

func GetPostsByUser(uuid string) ([]Post, error) {
	rows, err := DB.Query(`
		SELECT posts.id, posts.UUID, posts.title, posts.content, users.username, posts.createdAt
		FROM posts
		JOIN users ON users.UUID = posts.UUID
		WHERE posts.UUID = ?
		ORDER BY posts.createdAt DESC, posts.id DESC
	`, uuid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostsWithCounts(rows)
}

func GetLikedPostsByUser(uuid string) ([]Post, error) {
	rows, err := DB.Query(`
		SELECT posts.id, posts.UUID, posts.title, posts.content, users.username, posts.createdAt
		FROM posts
		JOIN users ON users.UUID = posts.UUID
		JOIN post_reactions ON post_reactions.postId = posts.id
		WHERE post_reactions.UUID = ? AND post_reactions.reaction = 1
		ORDER BY posts.createdAt DESC, posts.id DESC
	`, uuid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostsWithCounts(rows)
}

func scanPostsWithCounts(rows *sql.Rows) ([]Post, error) {
	var posts []Post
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

		posts = append(posts, post)
	}
	return posts, rows.Err()
}
