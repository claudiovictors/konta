package models

import "time"

type Category struct {
	ID         int64     `json:"id"`
	UserId     int64     `json:"user_id"`
	Name       string    `json:"name"`
	Created_at time.Time `json:"created_at"`
}
