package main

import (
	"fmt"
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
		fmt.Println(err)
		os.Exit(1)
	}
	defer db.DB.Close()

	api.Init()

	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	fmt.Printf("Сервер запущен на порту %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		os.Exit(1)
	}
}
