package handler

import (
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
