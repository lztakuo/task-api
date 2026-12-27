package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"task-api/internal/handler"
	"task-api/internal/middleware"
)

func main() {
	ctx := context.Background()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Println("JWT_SECRET is required")
		return
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Println("DATABASE_URL is required")
		return
	}

	database, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Println(err)
		return
	}

	defer database.Close()
	if err := database.Ping(ctx); err != nil {
		log.Println(err)
		return
	}

	http.HandleFunc("/livez", handler.Live)
	http.HandleFunc("/health", handler.Health)
	http.Handle("/me", middleware.Auth(secret, http.HandlerFunc(handler.Me)))
	http.Handle("/tasks", middleware.Auth(secret, handler.TasksHandler(database)))
	http.Handle("/tasks/{id}", middleware.Auth(secret, handler.TaskHandler(database)))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Println(err)
		return
	}
}
