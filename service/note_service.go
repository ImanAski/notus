package service

import (
	"context"
	"fmt"
	"notus/repo"
)

var (
	ErrNoteNotFound = "note not found"
	ErrInvalidNote  = "invalid note"
)

type NoteService interface {
	FindNote(ctx context.Context, id string) (repo.Note, error)
	ListNotes(ctx context.Context, limit, offset int) ([]repo.Note, error)
	CreateNote(ctx context.Context, title, content string) (repo.Note, error)
	DeleteNote(ctx context.Context, id string) error
	SearchVector(ctx context.Context, text string, threshold float64) ([]repo.Note, error)
}

type noteService struct {
	noteRepo         repo.NoteRepo
	embeddingService EmbeddingService
}

func NewNoteService(nrepo repo.NoteRepo, es EmbeddingService) NoteService {
	return &noteService{
		noteRepo:         nrepo,
		embeddingService: es,
	}
}

func (ns *noteService) SearchVector(ctx context.Context, text string, threshold float64) ([]repo.Note, error) {
	embedding, err := ns.embeddingService.Generate(text)
	if err != nil {
		return nil, err
	}
	return ns.noteRepo.SearchVector(embedding.Slice(), 10)
}

func (ns *noteService) ListNotes(ctx context.Context, limit, offset int) ([]repo.Note, error) {
	return ns.noteRepo.List(ctx, limit, offset)
}

func (ns *noteService) FindNote(ctx context.Context, id string) (repo.Note, error) {
	note, err := ns.noteRepo.FindById(ctx, id)
	if err != nil {
		return repo.Note{}, err
	}
	return note, nil
}

func (ns *noteService) CreateNote(ctx context.Context, title, content string) (repo.Note, error) {
	fullText := fmt.Sprintf("%s\n\n%s", title, content)

	embedding, err := ns.embeddingService.Generate(string(fullText))
	if err != nil {
		return repo.Note{}, err
	}

	note := repo.Note{
		Title:     title,
		Content:   content,
		Embedding: embedding,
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
