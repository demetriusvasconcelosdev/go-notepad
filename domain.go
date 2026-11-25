package main

import "time"

type Record struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (v Record) valid() bool { return len(v.Title) > 0 && len(v.Content) > 0 }

type Repository interface {
	All() []Record
	Get(string) (Record, bool)
	Put(Record) error
	Delete(string) error
}
