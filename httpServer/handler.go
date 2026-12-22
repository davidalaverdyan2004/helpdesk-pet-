package httpserver

import "helpdesk/internal/users"

type Handler struct {
	repo *users.Repository
}
