package httpserver

import (
	"helpdesk/internal/users"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StartHTTPServer(pool *pgxpool.Pool) error {
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from Docker"))
	})

	h := &Handler{repo: users.NewRepository(pool)}

	http.HandleFunc("POST /api/v1/users", h.CreateUser)
	http.HandleFunc("GET /api/v1/users", h.GetUsers)

	err := http.ListenAndServe(":8080", nil)
	if err == http.ErrServerClosed {
		return nil
	} else {
		return err
	}
}
