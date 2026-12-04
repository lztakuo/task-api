package middleware
import (
	"testing"
	"net/http"
	"net/http/httptest"
)

func TestBearerToken(t *testing.T) {
	want := "token"
	request := httptest.NewRequest(http.MethodGet, "/", nil); request.Header.Set("Authorization", "Bearer "+want)
	token, ok := bearerToken(request); if !ok || token != want { t.Fatal("invalid token") }
}

func TestBearerTokenMissing(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	_, ok := bearerToken(request); if ok { t.Fatal("should reject missing header") }
}

func TestBearerTokenNoPrefix(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil); request.Header.Set("Authorization", "testNoPrefix")
	_, ok := bearerToken(request); if ok { t.Fatal("should reject missing bearer prefix") }
}
