package main

import (
	"forum/database"
	"forum/routes"
	"forum/ws"
	"log"
)

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to create database:", err)
		return
	}
	defer database.DB.Close()
	hub := ws.NewHub()
	go hub.Run()
	routes.Route(hub)
}
