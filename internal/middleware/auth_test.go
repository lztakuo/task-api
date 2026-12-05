package middleware

import (
	"net/http"
	"net/http/httptest"
	"task-api/internal/jwt"
	"testing"
	"time"
)

func TestBearerToken(t *testing.T) {
	want := "token"
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+want)
	token, ok := bearerToken(request)
	if !ok || token != want {
		t.Fatal("invalid token")
	}
}

func TestBearerTokenMissing(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	_, ok := bearerToken(request)
	if ok {
		t.Fatal("should reject missing header")
	}
}

func TestBearerTokenNoPrefix(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "testNoPrefix")
	_, ok := bearerToken(request)
	if ok {
		t.Fatal("should reject missing bearer prefix")
	}
}

func TestAuthRejectsMissingToken(t *testing.T) {
	called := false
	secret := "secret"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	guarded := Auth(secret, next)
	guarded.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusUnauthorized)
	}
	if called {
		t.Fatalf("called is %t: want false", called)
	}
}

func TestAuthAcceptValidToken(t *testing.T) {
	called := false
	secret := "test-secret"
	timeToLive := time.Hour
	userID := 10
	token, err := jwt.Sign(userID, secret, timeToLive)
	if err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) { called = true })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	guarded := Auth(secret, next)
	guarded.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusOK)
	}
	if !called {
		t.Fatalf("called is %t: want %t", called, !called)
	}
}

func TestAuthPassesUserID(t *testing.T) {
	userID := 10
	secret := "test-secret"
	timeToLive := time.Hour
	gotID := 0
	gotOK := false
	token, err := jwt.Sign(userID, secret, timeToLive)
	if err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { gotID, gotOK = UserID(r.Context()) })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	guarded := Auth(secret, next)
	guarded.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusOK)
	}
	if !gotOK {
		t.Fatalf("gotOK is %t: want %t", gotOK, !gotOK)
	}
	if userID != gotID {
		t.Fatalf("gotID is %d: want %d", gotID, userID)
	}
}
