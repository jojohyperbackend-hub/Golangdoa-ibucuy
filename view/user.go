package view

import (
	"encoding/json"
	"net/http"

	"doa-ibucuy/model"
)

// RenderPing untuk health check
func RenderPing(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"app":    "doa-ibucuy",
	})
}

// RenderUsers menampilkan data user
func RenderUsers(w http.ResponseWriter, users []model.User) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(users)
}

// RenderError menampilkan error
func RenderError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	json.NewEncoder(w).Encode(map[string]string{
		"error": err.Error(),
	})
}
