package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ko4garM/final-task/internal/db"
)

const (
	defaultPort = "7540"
	webDir      = "./web"
)

func main() {
	port := os.Getenv("TODO_PORT")

	if port == "" {
		port = defaultPort
	}

	dbFile := os.Getenv("TODO_DBFILE")

	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatalf("error of initialization db: %v", err)
	}

	defer db.Close()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("server starts on port: %s", port)

	err := http.ListenAndServe(":"+port, nil)

	if err != nil {
		log.Fatalf("ERROR STARTING SERVER: %v", err)
	}
}
