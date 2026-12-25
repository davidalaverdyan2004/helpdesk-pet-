package users

import "time"

type User struct {
	ID          int       `json:"id"`
	FullName    string    `json:"full_name"`
	PhoneNumber *string   `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
}
