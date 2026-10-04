package database

import (
	"database/sql"
	"errors"
	"log"

	"github.com/gofrs/uuid"
	_ "modernc.org/sqlite"
)

type User struct {
	UUID     string
	Username string
	Password string
}

func CreateUser(username string, email string, password string) error {
	UID := uuid.Must(uuid.NewV4()).String()

	_, err := DB.Exec("INSERT INTO users (UUID, username, email, password) VALUES (?, ?, ?, ?)", UID, username, email, password)
	if err != nil {
		log.Println("sql error")

		return err
	}
	log.Println("added user successfully")

	return nil
}

func GetUserByUsername(username string) (*User, error) {
	var user User

	err := DB.QueryRow(
		"SELECT UUID, username, password FROM users WHERE username = ?",
		username,
	).Scan(&user.UUID, &user.Username, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func GetUsernameByUUID(uuid string) (string, error) {
	var username string

	err := DB.QueryRow(
		"SELECT username FROM users WHERE UUID = ?",
		uuid,
	).Scan(&username)

	return username, err
}

func GetUserByUUID(uuid string) (*User, error) {
	var user User

	err := DB.QueryRow(
		"SELECT UUID, username, password FROM users WHERE UUID = ?",
		uuid,
	).Scan(&user.UUID, &user.Username, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func UpdateUsername(uuid string, newUsername string) error {
	_, err := DB.Exec("UPDATE users SET username = ? WHERE UUID = ?", newUsername, uuid)
	return err
}

func UpdatePassword(uuid string, newHashedPassword string) error {
	_, err := DB.Exec("UPDATE users SET password = ? WHERE UUID = ?", newHashedPassword, uuid)
	return err
}

func CheckUser(username string, email string) error {
	var dbUser, dbEmail string

	err := DB.QueryRow(
		"SELECT username, email FROM users WHERE username = ? OR email = ?",
		username, email,
	).Scan(&dbUser, &dbEmail)

	if err == sql.ErrNoRows {
		return nil 
	}
	if err != nil {
		return err 
	}
	if dbUser == username {
		return errors.New("username is already taken")
	}
	if dbEmail == email {
		return errors.New("email is already taken")
	}

	return errors.New("user already exists")
}