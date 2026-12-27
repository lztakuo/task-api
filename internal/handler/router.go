package handler

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"task-api/internal/middleware"
	"task-api/internal/response"
)

func TaskHandler(database *pgxpool.Pool) http.HandlerFunc {
	get := GetTask(database)
	remove := DeleteTask(database)
	update := UpdateTask(database)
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

func TasksHandler(database *pgxpool.Pool) http.HandlerFunc {
	list := ListTasks(database)
	create := CreateTask(database)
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

func Me(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.UserID(request.Context())
	if !ok {
		response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		return
	}
	response.WriteJSON(writer, http.StatusOK, map[string]int{
		"user_id": userID,
	})
}

func Health(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		response.WriteJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	response.WriteJSON(writer, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func Live(writer http.ResponseWriter, request *http.Request) {
	writer.WriteHeader(http.StatusOK)
}

func Ready(check func() error) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if err := check(); err != nil {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		writer.WriteHeader(http.StatusOK)
	}
}
