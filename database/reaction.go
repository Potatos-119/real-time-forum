package database

import (
	"database/sql"
	"errors"
	"time"
)

type PostReaction struct {
	PostID    int
	UUID      string
	Reaction  int
	CreatedAt time.Time
}

type CommentReaction struct {
	CommentID int
	UUID      string
	Reaction  int
	CreatedAt time.Time
}

func GetPostReactionCounts(postID int) (map[int]int, error) {
	rows, err := DB.Query(`
        SELECT reaction, COUNT(*) 
        FROM post_reactions
        WHERE postId = ?
        GROUP BY reaction
    `, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[int]int{}
	for rows.Next() {
		var reactionValue int
		var count int
		if err := rows.Scan(&reactionValue, &count); err != nil {
			return nil, err
		}
		counts[reactionValue] = count
	}
	return counts, rows.Err()
}

func GetCommentReactionCounts(commentID int) (map[int]int, error) {
	rows, err := DB.Query(`
        SELECT reaction, COUNT(*) 
        FROM comment_reactions
        WHERE commentId = ?
        GROUP BY reaction
    `, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[int]int{}
	for rows.Next() {
		var reactionValue int
		var count int
		if err := rows.Scan(&reactionValue, &count); err != nil {
			return nil, err
		}
		counts[reactionValue] = count
	}
	return counts, rows.Err()
}

func GetUserPostReaction(postID int, UUID string) (int, bool, error) {
	var reaction int
	err := DB.QueryRow(`
        SELECT reaction
        FROM post_reactions
        WHERE postId = ? AND UUID = ?
    `, postID, UUID).Scan(&reaction)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, err
	}

	return reaction, true, nil
}

func GetUserCommentReaction(commentID int, UUID string) (int, bool, error) {
	var reaction int
	err := DB.QueryRow(`
        SELECT reaction
        FROM comment_reactions
        WHERE commentId = ? AND UUID = ?
    `, commentID, UUID).Scan(&reaction)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, err
	}

	return reaction, true, nil
}

func AddOrUpdatePostReaction(r *PostReaction) error {
	_, err := DB.Exec(`
        INSERT INTO post_reactions (postId, UUID, reaction, createdAt)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(postId, UUID) DO UPDATE SET reaction = excluded.reaction, createdAt = excluded.createdAt
    `, r.PostID, r.UUID, r.Reaction, time.Now())
	return err
}

func AddOrUpdateCommentReaction(r *CommentReaction) error {
	_, err := DB.Exec(`
        INSERT INTO comment_reactions (commentId, UUID, reaction, createdAt)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(commentId, UUID) DO UPDATE SET reaction = excluded.reaction, createdAt = excluded.createdAt
    `, r.CommentID, r.UUID, r.Reaction, time.Now())
	return err
}
