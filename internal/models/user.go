package models

type Register struct {
	// ID        uint64    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	// CreatedAt time.Time `json:"created_at"`
	// UpdatedAt time.Time `json:"updated_at"`
}

type User struct {
	ID           uint64
	PasswordHash string
}

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
