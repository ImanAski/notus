package service

import (
	"context"
	"notus/repo"
)

var (
	ErrNoteNotFound = "note not found"
	ErrInvalidNote  = "invalid note"
)

type NoteService interface {
	FindNote(ctx context.Context, id string) (repo.Note, error)
	CreateNote(ctx context.Context, title, content string) (repo.Note, error)
	DeleteNote(ctx context.Context, id string) error
}

type noteService struct {
	noteRepo repo.NoteRepo
}

func NewNoteService(nrepo repo.NoteRepo) NoteService {
	return &noteService{
		noteRepo: nrepo,
	}
}

func (ns *noteService) FindNote(ctx context.Context, id string) (repo.Note, error) {
	note, err := ns.noteRepo.FindById(ctx, id)
	if err != nil {
		return repo.Note{}, err
	}
	return note, nil
}

func (ns *noteService) CreateNote(ctx context.Context, title, content string) (repo.Note, error) {
	note := repo.Note{
		Title:   title,
		Content: content,
	}

	createdNote, err := ns.noteRepo.Save(ctx, note)
	if err != nil {
		return repo.Note{}, err
	}
	return createdNote, nil
}

func (ns *noteService) DeleteNote(ctx context.Context, id string) error {
	return ns.noteRepo.Delete(ctx, id)
}
