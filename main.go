package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Peras/go_final_project/pkg/api"
	"github.com/Peras/go_final_project/pkg/db"
)

const defaultPort = "7540"

func main() {
	port := defaultPort
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	dbFile := "scheduler.db"
	if envDB := os.Getenv("TODO_DBFILE"); envDB != "" {
		dbFile = envDB
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.DB.Close()

	password := os.Getenv("TODO_PASSWORD")
	api.Init(password)

	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	fmt.Printf("server started on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
