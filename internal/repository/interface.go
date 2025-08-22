package repository

import (
	"context"
	"notes-service/internal/models"
)

type NoteRepository interface {
	CreateNote(ctx context.Context, note *models.Note) error
	GetNote(ctx context.Context, id string) (*models.Note, error)
	UpdateNote(ctx context.Context, note *models.Note) error
	DeleteNote(ctx context.Context, id string) error
	GetAllNotes(ctx context.Context) ([]*models.Note, error)
}
