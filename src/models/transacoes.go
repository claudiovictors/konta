package models

import "time"

type Transactions struct {
	ID             int64     `json:"id"`
	UserId         int64     `json:"user_id"`
	Category_id    int64     `json:"category_id"`
	CategoryName   string    `json:"-"`
	Type           string    `json:"type"`
	Amount         float64   `json:"amount"`
	TransitionDate time.Time `json:"transaction_date"`
	Description    string    `json:"description"`
	Created_at     time.Time `json:"created_at"`
	Updated_at     time.Time `json:"updated_at"`
}
