package httpserver

type User struct {
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}
