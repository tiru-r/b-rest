package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"unicode"
)

type Response struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := slog.With("handler", "hello", "method", r.Method, "path", r.URL.Path)

	if r.Method != http.MethodGet {
		writeError(ctx, w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		logger.Warn("Empty name parameter")
		writeError(ctx, w, http.StatusBadRequest, "Name parameter is required")
		return
	}

	firstRune := []rune(strings.ToUpper(name))[0]
	if !unicode.IsLetter(firstRune) || firstRune > 'M' {
		logger.Info("Invalid name", "name", name, "first_char", string(firstRune))
		writeError(ctx, w, http.StatusBadRequest, "Name must start with A-M")
		return
	}

	response := Response{Message: "Hello " + name}
	writeJSON(ctx, w, http.StatusOK, response)
	logger.Info("Successfully handled request", "name", name)
}

func writeJSON(ctx context.Context, w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.ErrorContext(ctx, "Failed to encode JSON", "error", err)
	}
}

func writeError(ctx context.Context, w http.ResponseWriter, statusCode int, message string) {
	response := Response{Error: message}
	writeJSON(ctx, w, statusCode, response)
}