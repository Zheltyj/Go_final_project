package main

import (
	"log"
	"os"

	"Go_final_project/pkg/db"
	"Go_final_project/pkg/server"
)

func main() {
	dtbs, err := db.Init("scheduler.db")
	if err != nil {
		log.Printf("Database init error: %v", err)
		os.Exit(1)
	}
	db.DB = dtbs

	defer dtbs.Close()

	err = server.Run()
	if err != nil {
		log.Printf("Starting server error: %v", err)
		os.Exit(1)
	}
}
