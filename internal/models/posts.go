package models

type Post struct {
	ID      uint64
	Content string
}

type PostPayload struct {
	Content string `json:"content"`
}
