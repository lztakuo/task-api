package handler

import (
	"net/http"
	"strconv"
)

func IntQuery(request *http.Request, key string, fallback int) (int, error) {
	text := request.URL.Query().Get(key)
	if text == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}

	return value, nil
}
