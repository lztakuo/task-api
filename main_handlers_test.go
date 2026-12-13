package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"task-api/internal/handler"
	"task-api/internal/jwt"
	"task-api/internal/middleware"
	"testing"
	"time"
)

func TestUpdateTaskWrongMethod(t *testing.T) {
	handler := handler.UpdateTask(nil)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/tasks/1", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}

func TestUpdateTaskNoUser(t *testing.T) {
	handler := handler.UpdateTask(nil)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPatch, "/tasks/1", nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestUpdateTaskEmptyBody(t *testing.T) {
	userID := 1
	secret := "secret"
	oneHour := time.Hour
	token, err := jwt.Sign(userID, secret, oneHour)
	if err != nil {
		t.Fatal(err)
	}

	handler := middleware.Auth(secret, handler.UpdateTask(nil))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{}`))
	request.Header.Set("Authorization", "Bearer "+token)
	request.SetPathValue("id", "7")

	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status is %d: want %d", recorder.Code, http.StatusBadRequest)
	}
}
