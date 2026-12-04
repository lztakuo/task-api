package middleware
import (
	"strings"
	"net/http"
	"task-api/internal/response"
	"task-api/internal/jwt"
)

func bearerToken(request *http.Request) (string, bool) {
	header := request.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer "); if !ok || token == "" { return "", false }
	return token, true
}

func Auth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		token, ok := bearerToken(request); if !ok { response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error": "unauthorized"}); return }
		_, err := jwt.Verify(token, secret); if err != nil { response.WriteJSON(writer, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
		next.ServeHTTP(writer, request)
	})
}
