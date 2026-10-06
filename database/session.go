package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/gofrs/uuid"
)

const SessionDuration = 24 * time.Hour

func CreateSession(UUID string) (string, error) {
	_, err := DB.Exec("DELETE FROM sessions WHERE UUID = ?", UUID)
	if err != nil {
		return "", err
	}

	id := uuid.Must(uuid.NewV4()).String()
	expiresAt := time.Now().Add(SessionDuration)

	_, err = DB.Exec("INSERT INTO sessions (id, UUID, expiresAt) VALUES (?, ?, ?)", id, UUID, expiresAt)
	if err != nil {
		fmt.Printf("CreateSession error: %v\n", err)
		return "", err
	}

	return id, nil
}

func ValidateSession(token string) (string, bool) {

	var userID string
	var expiresAt time.Time

	err := DB.QueryRow(
		"SELECT UUID, expiresAt FROM sessions WHERE id = ?",
		token,
	).Scan(&userID, &expiresAt)

	if err != nil {
		if err != sql.ErrNoRows {
			log.Println("session lookup error:", err)
		}
		return "", false
	}

	if time.Now().After(expiresAt) {
		_, err := DB.Exec(
			"DELETE FROM sessions WHERE id = ?",
			token,
		)
		if err != nil {
			log.Println("failed to delete expired session:", err)
		}
		return "", false
	}

	return userID, true
}

func DeleteSession(token string) error {
	_, err := DB.Exec("DELETE FROM sessions WHERE id = ?", token)
	if err != nil {
		log.Printf("DeleteSession error: %v\n", err)
	}
	return err
}
