package middleware

import (
	"context"
	"net/http"
	"strings"
	"task-api/internal/jwt"
	"task-api/internal/response"
)

type contextKey string

const userIDKey contextKey = "userID"

func UserID(ctx context.Context) (int, bool) {
	value := ctx.Value(userIDKey)
	id, ok := value.(int)
	return id, ok
}

func bearerToken(request *http.Request) (string, bool) {
	header := request.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		return "", false
	}
	return token, true
}

func Auth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		token, ok := bearerToken(request)
		if !ok {
			response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		userID, err := jwt.Verify(token, secret)
		if err != nil {
			response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		ctx := context.WithValue(request.Context(), userIDKey, userID)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}
