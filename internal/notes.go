package internal

import (
	"context"
	"time"
)

type Note struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type NoteRepo interface {
	FindNote(ctx context.Context, id string)
}

func NewNote(title, content string) (*Note, error) {
	note := &Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now().Format(time.RFC3339),
		UpdatedAt: time.Now().Format(time.RFC3339),
	}
	return note, nil
}
