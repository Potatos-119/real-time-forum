package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() error {
	var err error
	DB, err = sql.Open("sqlite3", "./test.db?_foreign_keys=on")
	if err != nil {
		return err
	}
	if err = DB.Ping(); err != nil {
		return err
	}
	return CreateTables()
}

func CreateTables() error {
	paths := []string{"./database/createtables.sql", "./createtables.sql", "../database/createtables.sql"}
	content, err := readSQLFile(paths)
	if err != nil {
		return err
	}
	sqlStmt := string(content)

	_, err = DB.Exec(sqlStmt)
	if err != nil {
		return err
	}
	log.Println("Tables created successfully")

	return nil
}

func readSQLFile(paths []string) ([]byte, error) {
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err == nil {
			return content, nil
		}
	}
	return nil, os.ErrNotExist
}
