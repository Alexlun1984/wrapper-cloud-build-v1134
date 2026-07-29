package rag

import "time"

const DefaultHistoryLimit = 10

type ChatExchange struct {
	ID        string     `json:"id"`
	Question  string     `json:"question"`
	Answer    ChatAnswer `json:"answer"`
	CreatedAt time.Time  `json:"createdAt"`
}
