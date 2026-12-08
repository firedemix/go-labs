package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"lab8/internal/apperr"
)

type errorResponse struct {
	Error string `json:"error"`
}
func apperrInternal() error { return apperr.Internal(nil) }

// WriteError — единая точка ответа с ошибкой.
func WriteError(w http.ResponseWriter, err error) {
	var ae *apperr.AppError
	if errors.As(err, &ae) {
		if ae.Code >= 500 {
			log.Printf("internal error: %v", ae.Err)
		}
		writeJSON(w, ae.Code, errorResponse{Error: ae.Message})
		return
	}
	log.Printf("unexpected error: %v", err)
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}