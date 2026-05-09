package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Tag struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name      string    `gorm:"type:varchar(100);not null;unique" json:"name"`
	Color     string    `gorm:"type:varchar(7);not null" json:"color"`
	CreatedAt time.Time `json:"created_at"`
	Notes     []Note    `gorm:"many2many:note_tags;" json:"notes"`
}

func (t *Tag) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == "" {
		uid, err := uuid.NewV7()
		if err != nil {
			return err
		}
		t.ID = uid.String()
	}
	return nil
}

func (Tag) TableName() string {
	return "tags"
}

type NoteTag struct {
	NoteID    string    `gorm:"primaryKey;type:uuid" json:"note_id"`
	TagID     string    `gorm:"primaryKey;type:uuid" json:"tag_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (NoteTag) TableName() string {
	return "note_tags"
}

type TagRepo interface {
	FindTagByID(ctx context.Context, tagID string) (*Tag, error)
	ListTags(ctx context.Context, limit, offest int) ([]Tag, error)
	CreateTag(ctx context.Context, tag *Tag) error
	Delete(ctx context.Context, tagID string) error
}

type tagRepo struct{}

func (t tagRepo) FindTagByID(ctx context.Context, tagID string) (*Tag, error) {
	//TODO implement me
	panic("implement me")
}

func (t tagRepo) ListTags(ctx context.Context, limit, offest int) ([]Tag, error) {
	//TODO implement me
	panic("implement me")
}

func (t tagRepo) CreateTag(ctx context.Context, tag *Tag) error {
	//TODO implement me
	panic("implement me")
}

func (t tagRepo) Delete(ctx context.Context, tagID string) error {
	//TODO implement me
	panic("implement me")
}
