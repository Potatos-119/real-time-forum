package main

import (
	"forum/database"
	"forum/routes"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to create database:", err)
		return
	}
	defer database.DB.Close()
	routes.Route()
}
