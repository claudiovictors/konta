package models

import "time"

type Category struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Created_at time.Time `json:"created_at"`
}
