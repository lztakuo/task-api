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

func TestAuthRejectsMissingToken(t *testing.T) {
	called := false
	secret := "secret"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	guarded := Auth(secret, next); guarded.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized { t.Fatalf("status is %d: want %d", recorder.Code, http.StatusUnauthorized) }
	if called { t.Fatalf("called is %t: want false", called) }
}
