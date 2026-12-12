package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIntQuery(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/tasks?limit=5&offset=20&page=1", nil)
	value, err := IntQuery(request, "limit", 10)
	if err != nil || value != 5 {
		t.Fatalf("limit got %d: want %d", value, 5)
	}

	value, err = IntQuery(request, "offset", 0)
	if err != nil || value != 20 {
		t.Fatalf("offset get %d: want %d", value, 20)
	}

	value, err = IntQuery(request, "page", 7)
	if err != nil || value != 1 {
		t.Fatalf("page get %d: want %d", value, 1)
	}
}

func TestIntQueryInvalid(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/tasks?limit=abc", nil)
	_, err := IntQuery(request, "limit", 10)
	if err == nil {
		t.Fatal("should be reject")
	}
}
