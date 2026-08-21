// Package httpx provides shared helpers for the HTTP transport layer.
package httpx

import (
	"errors"
	"net/http"
	"strconv"
)

// ParseQueryInt32 parses an optional base-10 query parameter.
func ParseQueryInt32(r *http.Request, key string, defaultValue int32) (int32, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 32)
	return int32(parsed), err
}

// ParseID parses a positive 32-bit resource ID.
func ParseID(value string) (int32, error) {
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil || parsed <= 0 {
		return 0, errors.New("invalid id")
	}

	return int32(parsed), nil
}
