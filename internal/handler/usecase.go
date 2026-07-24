package handler

import (
	"context"
	entity "karhub/internal/usecase/part"
	"github.com/google/uuid"
)

type PartsUsecase interface {
	Create(ctx context.Context, part entity.Part) (res entity.Part, err error)
	List(ctx context.Context) ([]entity.Part, error)
	ReadByCategory(ctx context.Context, category string) ([]entity.Part, error)
	Update(ctx context.Context, part entity.Part) (res entity.Part, err error)
	Delete(ctx context.Context, id uuid.UUID) error
	RestockPriority(ctx context.Context) ([]entity.RestockPriority, error)
}
