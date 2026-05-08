package repo

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Tag struct {
	ID        string    `gorm:"primaryKey;type:string" json:"id"`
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
