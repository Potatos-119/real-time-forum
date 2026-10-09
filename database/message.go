package database

import (
	"database/sql"
	"time"
)

type Message struct {
	ID           int64     `json:"id"`
	From         string    `json:"from"`
	FromUsername string    `json:"fromUsername"`
	To           string    `json:"to"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"createdAt"`
}

type ChatUser struct {
	UUID          string  `json:"id"`
	Username      string  `json:"username"`
	LastMessageAt *string `json:"lastMessageAt"`
	Unread        int     `json:"unread"`
	SeenID        int64   `json:"seenId"`
}

func SaveMessage(senderID, receiverID, content string) (*Message, error) {
	createdAt := time.Now().UTC()
	result, err := DB.Exec(
		"INSERT INTO messages (senderId, receiverId, content, createdAt) VALUES (?, ?, ?, ?)",
		senderID, receiverID, content, createdAt,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	username, err := GetUsernameByUUID(senderID)
	if err != nil {
		return nil, err
	}

	return &Message{
		ID:           id,
		From:         senderID,
		FromUsername: username,
		To:           receiverID,
		Content:      content,
		CreatedAt:    createdAt,
	}, nil
}

func GetMessages(userA, userB string, beforeID int64, limit int) ([]Message, error) {
	rows, err := DB.Query(`
		SELECT m.id, m.senderId, u.username, m.receiverId, m.content, m.createdAt
		FROM messages m
		JOIN users u ON u.UUID = m.senderId
		WHERE ((m.senderId = ? AND m.receiverId = ?) OR (m.senderId = ? AND m.receiverId = ?))
		  AND (? = 0 OR m.id < ?)
		ORDER BY m.id DESC
		LIMIT ?
	`, userA, userB, userB, userA, beforeID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0, limit)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.From, &message.FromUsername, &message.To, &message.Content, &message.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, nil
}

func GetChatUsers(userID string) ([]ChatUser, error) {
	rows, err := DB.Query(`
		SELECT u.UUID, u.username,
			(SELECT MAX(m.createdAt) FROM messages m
			 WHERE (m.senderId = u.UUID AND m.receiverId = ?) OR (m.senderId = ? AND m.receiverId = u.UUID)) AS lastMessageAt,
			(SELECT COUNT(*) FROM messages m
			 WHERE m.senderId = u.UUID AND m.receiverId = ?
			   AND m.id > COALESCE((SELECT r.lastReadId FROM message_reads r WHERE r.userId = ? AND r.otherId = u.UUID), 0)) AS unread,
			COALESCE((SELECT r.lastReadId FROM message_reads r WHERE r.userId = u.UUID AND r.otherId = ?), 0) AS seenId
		FROM users u
		WHERE u.UUID != ?
		ORDER BY CASE WHEN lastMessageAt IS NULL THEN 1 ELSE 0 END,
			lastMessageAt DESC, u.username COLLATE NOCASE ASC
	`, userID, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]ChatUser, 0)
	for rows.Next() {
		var user ChatUser
		var lastMessageAt sql.NullString
		if err := rows.Scan(&user.UUID, &user.Username, &lastMessageAt, &user.Unread, &user.SeenID); err != nil {
			return nil, err
		}
		if lastMessageAt.Valid {
			user.LastMessageAt = &lastMessageAt.String
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// marks otherID's messages to userID as read and returns the newest message id
func MarkMessagesRead(userID, otherID string) (int64, error) {
	var lastReadID int64
	err := DB.QueryRow(
		"SELECT COALESCE(MAX(id), 0) FROM messages WHERE senderId = ? AND receiverId = ?",
		otherID, userID,
	).Scan(&lastReadID)
	if err != nil {
		return 0, err
	}

	_, err = DB.Exec(`
		INSERT INTO message_reads (userId, otherId, lastReadId)
		VALUES (?, ?, ?)
		ON CONFLICT(userId, otherId) DO UPDATE SET lastReadId = excluded.lastReadId
	`, userID, otherID, lastReadID)
	return lastReadID, err
}
