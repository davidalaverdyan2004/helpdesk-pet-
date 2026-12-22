package httpserver

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {

	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "err json", http.StatusBadRequest)
		return
	}

	if user.FullName == "" {
		http.Error(w, "пустая строка в имени", http.StatusBadRequest)
		return
	}

	id, createdAt, err := h.repo.CreateUser(r.Context(), user.FullName, user.PhoneNumber)
	if err != nil {
		http.Error(w, "could not create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"id":           id,
		"full_name":    user.FullName,
		"phone_number": user.PhoneNumber,
		"created_at":   createdAt,
	})
}
