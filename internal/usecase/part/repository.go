package part

import (
	"context"
	"github.com/google/uuid"
)

type Repository interface {
	Insert(ctx context.Context, part Part) error
	GetAll(ctx context.Context) ([]Part, error)
	GetByCategory(ctx context.Context, category string) ([]Part, error)
	Update(ctx context.Context, part Part) (Part, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
