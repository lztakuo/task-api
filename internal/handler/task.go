package handler

import (
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"strconv"
	"task-api/internal/middleware"
	"task-api/internal/response"
)

func DeleteTask(database *pgxpool.Pool) http.HandlerFunc {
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

func GetTask(database *pgxpool.Pool) http.HandlerFunc {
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

		var task TaskResponse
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

func UpdateTask(database *pgxpool.Pool) http.HandlerFunc {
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

		var body UpdateTaskRequest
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

		var task TaskResponse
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

func CreateTask(database *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			response.WriteJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var body CreateTaskRequest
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

		var task TaskResponse
		err := database.QueryRow(
			request.Context(),
			`INSERT INTO tasks (user_id, title)
			VALUES ($1, $2) RETURNING id, title, status`,
			userID, body.Title,
		).Scan(&task.ID, &task.Title, &task.Status)
		if err != nil {
			log.Println(err)
			response.WriteJSON(writer, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			return
		}
		response.WriteJSON(writer, http.StatusCreated, task)
	}
}

func ListTasks(database *pgxpool.Pool) http.HandlerFunc {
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

		limit, err := IntQuery(request, "limit", 10)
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

		offset, err := IntQuery(request, "offset", 0)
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

		tasks := []TaskResponse{}
		for rows.Next() {
			var task TaskResponse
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
