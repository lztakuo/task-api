package middleware
import (
	"strings"
	"net/http"
)

func bearerToken(request *http.Request) (string, bool) {
	header := request.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer "); if !ok || token == "" { return "", false }
	return token, true
}
