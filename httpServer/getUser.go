package httpserver

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListUsers(r.Context())
	if err != nil {
		http.Error(w, "not list users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Countent-type", "application/json")
	json.NewEncoder(w).Encode(list)
}
