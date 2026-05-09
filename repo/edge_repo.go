package repo

import (
	"context"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type Edge struct {
	ID        string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	From      string         `gorm:"primaryKey;type:uuid;not null" json:"from"`
	To        string         `gorm:"primaryKey;type:uuid;not null" json:"to"`
	Weight    float64        `gorm:"default:1.0" json:"weight"`
	Metadata  datatypes.JSON `gorm:"type:jsonb" json:"metadata"`
	CreatedAt time.Time      `json:"created_at"`

	FromNote Note `gorm:"foreignKey:From" json:"from_note,omitempty"`
	ToNote   Note `gorm:"foreignKey:To" json:"to_note"`
}

func (Edge) TableName() string {
	return "edges"
}

func (e *Edge) BeforeCreate(tx *gorm.DB) (err error) {
	if e.ID == "" {
		uid, err := uuid.NewV7()
		if err != nil {
			return err
		}
		e.ID = uid.String()
	}
	return nil
}

type EdgeRepo interface {
	FindById(ctx context.Context, id string) (*Edge, error)
	Save(ctx context.Context, edge *Edge) error
	DeleteById(ctx context.Context, id string) error
}
