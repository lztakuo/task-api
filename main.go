package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"task-api/internal/response"
	"task-api/internal/middleware"
)

func me(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.UserID(request.Context())
	if !ok { response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{ "error": "invalid token" }); return }
	response.WriteJSON(writer, http.StatusOK, map[string]int{
		"user_id": userID,
	})
}

func health(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		response.WriteJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	response.WriteJSON(writer, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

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

	http.HandleFunc("/health", health)
	http.Handle("/me", middleware.Auth(secret, http.HandlerFunc(me)))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Println(err)
		return
	}
}
