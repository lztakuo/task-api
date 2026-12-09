package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"strconv"
	"task-api/internal/middleware"
	"task-api/internal/response"
)

type createTaskRequest struct {
	Title string `json:"title"`
}

type updateTaskRequest struct {
	Title  *string `json:"title"`
	Status *string `json:"status"`
}

type taskResponse struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

func intQuery(request *http.Request, key string, fallback int) (int, error) {
	text := request.URL.Query().Get(key)
	if text == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}

	return value, nil
}

func getTask(database *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			response.WriteJSON(
				writer,
				http.StatusMethodNotAllowed,
				map[string]string{
					"error": "method not allowed",
				},
			)
			return
		}

		userID, ok := middleware.UserID(request.Context())
		if !ok || userID <= 0 {
			response.WriteJSON(
				writer,
				http.StatusUnauthorized,
				map[string]string{
					"error": "unauthorized",
				},
			)
			return
		}

		idText := request.PathValue("id")
		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		var task taskResponse
		err = database.QueryRow(
			request.Context(),
			"SELECT id, title, status FROM tasks WHERE user_id = $1 AND id = $2",
			userID,
			id,
		).Scan(&task.ID, &task.Title, &task.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			response.WriteJSON(
				writer,
				http.StatusNotFound,
				map[string]string{
					"error": "not found",
				},
			)
			return
		}
		if err != nil {
			log.Println(err)
			response.WriteJSON(
				writer,
				http.StatusInternalServerError,
				map[string]string{
					"error": "internal server error",
				},
			)
			return
		}

		response.WriteJSON(
			writer,
			http.StatusOK,
			task,
		)
	}
}

func updateTask(database *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPatch {
			response.WriteJSON(
				writer,
				http.StatusMethodNotAllowed,
				map[string]string{
					"error": "method not allowed",
				},
			)
			return
		}

		userID, ok := middleware.UserID(request.Context())
		if !ok || userID <= 0 {
			response.WriteJSON(
				writer,
				http.StatusUnauthorized,
				map[string]string{
					"error": "unauthorized",
				},
			)
			return
		}

		idText := request.PathValue("id")
		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		var body updateTaskRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		if body.Title == nil && body.Status == nil {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		if body.Title != nil && *body.Title == "" {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		if body.Status != nil && *body.Status != "todo" && *body.Status != "done" {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		var task taskResponse
		err = database.QueryRow(
			request.Context(),
			"UPDATE tasks SET title = COALESCE($1, title), status = COALESCE($2, status) WHERE id = $3 AND user_id = $4 RETURNING id, title, status",
			body.Title,
			body.Status,
			id,
			userID,
		).Scan(&task.ID, &task.Title, &task.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			response.WriteJSON(
				writer,
				http.StatusNotFound,
				map[string]string{
					"error": "not found",
				},
			)
			return
		}

		if err != nil {
			log.Println(err)
			response.WriteJSON(
				writer,
				http.StatusInternalServerError,
				map[string]string{
					"error": "internal server error",
				},
			)
			return
		}

		response.WriteJSON(
			writer,
			http.StatusOK,
			task,
		)
	}
}

func deleteTask(database *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodDelete {
			response.WriteJSON(
				writer,
				http.StatusMethodNotAllowed,
				map[string]string{
					"error": "method not allowed",
				},
			)
			return
		}

		userID, ok := middleware.UserID(request.Context())
		if !ok || userID <= 0 {
			response.WriteJSON(
				writer,
				http.StatusUnauthorized,
				map[string]string{
					"error": "unauthorized",
				},
			)
			return
		}

		idText := request.PathValue("id")
		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		tag, err := database.Exec(
			request.Context(),
			"DELETE FROM tasks WHERE user_id = $1 AND id = $2",
			userID,
			id,
		)

		if err != nil {
			log.Println(err)
			response.WriteJSON(
				writer,
				http.StatusInternalServerError,
				map[string]string{
					"error": "internal server error",
				},
			)
			return
		}
		if tag.RowsAffected() == 0 {
			response.WriteJSON(
				writer,
				http.StatusNotFound,
				map[string]string{
					"error": "not found",
				},
			)
			return
		}

		writer.WriteHeader(http.StatusNoContent)

	}
}

func createTask(database *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			response.WriteJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var body createTaskRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			response.WriteJSON(writer, http.StatusBadRequest, map[string]string{"error": "bad request"})
			return
		}
		if body.Title == "" {
			response.WriteJSON(writer, http.StatusBadRequest, map[string]string{"error": "title is required"})
			return
		}

		userID, ok := middleware.UserID(request.Context())
		if !ok {
			response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if userID <= 0 {
			response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "invalid user id"})
			return
		}
		tag, err := database.Exec(request.Context(), "INSERT INTO tasks (user_id, title) VALUES ($1, $2)", userID, body.Title)
		if err != nil {
			log.Println(err)
			response.WriteJSON(writer, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			return
		}
		if tag.RowsAffected() != 1 {
			log.Printf("affected %d: want %d", tag.RowsAffected(), 1)
			response.WriteJSON(writer, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			return
		}
		response.WriteJSON(writer, http.StatusCreated, map[string]string{"title": body.Title})
	}
}

func listTasks(database *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			response.WriteJSON(
				writer,
				http.StatusMethodNotAllowed,
				map[string]string{
					"error": "method not allowed",
				},
			)
			return
		}

		userID, ok := middleware.UserID(request.Context())
		if !ok || userID <= 0 {
			response.WriteJSON(
				writer,
				http.StatusUnauthorized,
				map[string]string{
					"error": "unauthorized",
				},
			)
			return
		}

		limit, err := intQuery(request, "limit", 10)
		if err != nil || limit < 1 || limit > 100 {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		offset, err := intQuery(request, "offset", 0)
		if err != nil || offset < 0 {
			response.WriteJSON(
				writer,
				http.StatusBadRequest,
				map[string]string{
					"error": "bad request",
				},
			)
			return
		}

		rows, err := database.Query(
			request.Context(),
			"SELECT id, title, status FROM tasks WHERE user_id = $1 ORDER BY id LIMIT $2 OFFSET $3",
			userID,
			limit,
			offset,
		)

		if err != nil {
			log.Println(err)
			response.WriteJSON(
				writer,
				http.StatusInternalServerError,
				map[string]string{
					"error": "internal server error",
				},
			)
			return
		}
		defer rows.Close()

		tasks := []taskResponse{}
		for rows.Next() {
			var task taskResponse
			err := rows.Scan(&task.ID, &task.Title, &task.Status)
			if err != nil {
				log.Println(err)
				response.WriteJSON(
					writer,
					http.StatusInternalServerError,
					map[string]string{
						"error": "internal server error",
					},
				)
				return
			}

			tasks = append(tasks, task)
		}

		if err := rows.Err(); err != nil {
			log.Println(err)
			response.WriteJSON(
				writer,
				http.StatusInternalServerError,
				map[string]string{
					"error": "internal server error",
				},
			)
			return
		}

		response.WriteJSON(
			writer, http.StatusOK, tasks,
		)

	}
}

func taskHandler(database *pgxpool.Pool) http.HandlerFunc {
	get := getTask(database)
	remove := deleteTask(database)
	update := updateTask(database)
	return func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodGet:
			get.ServeHTTP(writer, request)
		case http.MethodDelete:
			remove.ServeHTTP(writer, request)
		case http.MethodPatch:
			update.ServeHTTP(writer, request)
		default:
			response.WriteJSON(
				writer,
				http.StatusMethodNotAllowed,
				map[string]string{
					"error": "method not allowed",
				},
			)
		}
	}
}

func tasksHandler(database *pgxpool.Pool) http.HandlerFunc {
	list := listTasks(database)
	create := createTask(database)
	return func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodGet:
			list.ServeHTTP(writer, request)
		case http.MethodPost:
			create.ServeHTTP(writer, request)
		default:
			response.WriteJSON(
				writer,
				http.StatusMethodNotAllowed,
				map[string]string{
					"error": "method not allowed",
				},
			)
		}
	}
}

func me(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.UserID(request.Context())
	if !ok {
		response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		return
	}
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
	http.Handle("/tasks", middleware.Auth(secret, tasksHandler(database)))
	http.Handle("/tasks/{id}", middleware.Auth(secret, taskHandler(database)))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Println(err)
		return
	}
}
