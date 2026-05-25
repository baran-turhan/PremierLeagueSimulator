package model

import "time"

// Team represents a football team and its simulation strength.
type Team struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Strength  int       `json:"strength"`
	CreatedAt time.Time `json:"created_at"`
}
