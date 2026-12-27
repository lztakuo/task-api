package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadyOKWhenCheckPasses(t *testing.T) {
	h := Ready(func() error { return nil })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	h(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d: want %d",
			recorder.Code,
			http.StatusOK,
		)
	}
}

func TestReadyUnavailableWhenCheckFails(t *testing.T) {
	h := Ready(func() error { return errors.New("boom") })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	h(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status is %d: want %d",
			recorder.Code,
			http.StatusServiceUnavailable,
		)
	}
}
