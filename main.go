package main

import (
	"log"

	"Go_final_project/pkg/db"
	"Go_final_project/pkg/server"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal("Database init error:", err)
	}

	defer db.Close()

	err = server.Run()
	if err != nil {
		log.Fatal("Starting server error:", err)
	}
}
