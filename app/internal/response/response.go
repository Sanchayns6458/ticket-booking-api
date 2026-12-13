// Package response gives every API endpoint the same JSON shape.
//
// Success: {"status": true,  "message": "events fetched successfully", "data": [...]}
// Error:   {"status": false, "message": "event not found"}
package response

import (
	"encoding/json"
	"net/http"
)

// Messages shared by every module.
const (
	MsgInternalServerError = "internal server error"
)

type SuccessResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

func SuccessResponseHandler(message string, data interface{}) SuccessResponse {
	return SuccessResponse{
		Status:  true,
		Message: message,
		Data:    data,
	}
}

func ErrorResponseHandler(message string) ErrorResponse {
	return ErrorResponse{
		Status:  false,
		Message: message,
	}
}

// Success writes a success response with the given HTTP status code.
func Success(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	writeJSON(w, statusCode, SuccessResponseHandler(message, data))
}

// Error writes an error response with the given HTTP status code.
func Error(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, ErrorResponseHandler(message))
}

func writeJSON(w http.ResponseWriter, statusCode int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(body)
}
