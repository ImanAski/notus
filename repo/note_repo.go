package repo

import (
	"context"
	"github.com/pgvector/pgvector-go"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Note struct {
	ID      string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Title   string `gorm:"type:varchar(500);not null" json:"title"`
	Content string `gorm:"type:text;not null" json:"content"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Embedding pgvector.Vector `gorm:"type:vector(768)" json:"embedding,omitempty"`

	Tags          []Tag  `gorm:"many2many:note_tags;" json:"tags"`
	InboundEdges  []Edge `gorm:"foreignKey:To" json:"inbound_edges"`
	OutboundEdges []Edge `gorm:"foreignKey:From" json:"outbound_edges"`
}

func (n *Note) BeforeCreate(tx *gorm.DB) (err error) {
	if n.ID == "" {
		uid, err := uuid.NewV7()
		if err != nil {
			return err
		}
		n.ID = uid.String()
	}
	return nil
}

func (Note) TableName() string {
	return "notes"
}

type NoteRepo interface {
	FindById(ctx context.Context, id string) (Note, error)
	List(ctx context.Context, limit, offset int) ([]Note, error)
	Save(ctx context.Context, note Note) (Note, error)
	SearchVector(embedding []float32, threshold float64) ([]Note, error)
	Delete(ctx context.Context, id string) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) NoteRepo {
	return &userRepo{db: db}

}

func (ur *userRepo) List(ctx context.Context, limit, offset int) ([]Note, error) {
	notes, err := gorm.G[Note](ur.db).
		Preload("Tags", nil).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(ctx)
	return notes, err

}

func (ur *userRepo) SearchVector(embedding []float32, threshold float64) ([]Note, error) {
	var notes []Note
	vec := pgvector.NewVector(embedding)

	err := ur.db.
		Select("*, embedding <=> ? as distance", vec).
		Order("distance").
		Limit(10).
		Find(&notes).Error

	return notes, err

}

func (ur *userRepo) FindById(ctx context.Context, id string) (Note, error) {
	note, err := gorm.
		G[Note](ur.db).
		Preload("Tags", nil).
		Where("id = ?", id).First(ctx)
	return note, err
}

func (ur *userRepo) Save(ctx context.Context, note Note) (Note, error) {
	if err := gorm.G[Note](ur.db).Create(ctx, &note); err != nil {
		return Note{}, err
	}
	return note, nil
}

func (ur *userRepo) Delete(ctx context.Context, id string) error {
	if _, err := gorm.G[Note](ur.db).Where("id = ?", id).Delete(ctx); err != nil {
		return err
	}
	return nil
}
