package domain

import "time"

type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (v Note) Valid() bool { return len(v.Title) > 0 && len(v.Content) > 0 }
