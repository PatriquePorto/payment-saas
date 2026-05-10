package response

import (
	"encoding/json"
	"net/http"
)

// JSONResponse is a struct that represents a JSON response

type JSONResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// JSON is a helper function that writes a JSON response to the client

func JSON(w http.ResponseWriter, statusCode int, payload JSONResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(payload)

}

// Success is a helper function that writes a success JSON response to the client

func Success(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	JSON(w, statusCode, JSONResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error is a helper function that writes an error JSON response to the client
func Error(w http.ResponseWriter, statusCode int, message string, err interface{}) {
	JSON(w, statusCode, JSONResponse{
		Success: false,
		Message: message,
		Error:   err,
	})
}
