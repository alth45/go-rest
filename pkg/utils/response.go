package utils

import (
	"encoding/json"
	"errors"
	"net/http"

	"book-api/pkg/apperror"
)

type Response struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Message string     `json:"message,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    apperror.ErrCode `json:"code"`
	Message string           `json:"message"`
	Details []string         `json:"details,omitempty"`
}

func WriteSuccess(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data:    data,
	})
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *apperror.AppError

	// Cek apakah ini AppError atau error biasa
	if !errors.As(err, &appErr) {
		// Error tak terduga → tutupin detailnya dari client
		appErr = apperror.NewInternal()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.StatusCode)
	json.NewEncoder(w).Encode(Response{
		Success: false,
		Error: &ErrorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}
