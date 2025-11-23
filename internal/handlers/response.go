package handlers

import (
	"encoding/json"
	"net/http"
	"pr-reviewer-service/internal/models"
)

// RespondJSON отправляет JSON ответ
func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// RespondError отправляет ответ об ошибке в стандартном формате
func RespondError(w http.ResponseWriter, status int, code models.ErrorCode, message string) {
	response := models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    code,
			Message: message,
		},
	}
	RespondJSON(w, status, response)
}
