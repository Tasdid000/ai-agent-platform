package models

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLM interface {
	Chat([]Message) (string, error)
	Name() string
}