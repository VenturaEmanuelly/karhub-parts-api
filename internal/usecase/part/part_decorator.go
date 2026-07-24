package part

import (
	"context"
	"karhub/pkg/telemetry"
	"time"

	"github.com/google/uuid"
)

type partsDecorator struct {
	parts *part
}

func (p *partsDecorator) Create(ctx context.Context, parts Part) (Part, error) {

	defer telemetry.TrackDuration(ctx, "/parts/create", time.Now())

	defer telemetry.TrackRequests(ctx, "/parts/create")

	return p.parts.Create(ctx, parts)

}

func (p *partsDecorator) List(ctx context.Context) ([]Part, error) {

	defer telemetry.TrackDuration(ctx, "/parts/list", time.Now())

	defer telemetry.TrackRequests(ctx, "/parts/list")

	return p.parts.List(ctx)

}

func (p *partsDecorator) ReadByCategory(ctx context.Context, category string) ([]Part, error) {

	defer telemetry.TrackDuration(ctx, "/parts/category", time.Now())

	defer telemetry.TrackRequests(ctx, "/parts/category")

	return p.parts.ReadByCategory(ctx, category)
}

func (p *partsDecorator) Update(ctx context.Context, part Part) (res Part, err error) {

	defer telemetry.TrackDuration(ctx, "/parts/update", time.Now())

	defer telemetry.TrackRequests(ctx, "/parts/update")

	return p.parts.Update(ctx, part)
}

func (p *partsDecorator) Delete(ctx context.Context, id uuid.UUID) error {

	defer telemetry.TrackDuration(ctx, "/parts/delete/:id", time.Now())

	defer telemetry.TrackRequests(ctx, "/parts/delete/:id")

	return p.parts.Delete(ctx, id)
}

func (p *partsDecorator) RestockPriority(ctx context.Context) ([]RestockPriority, error){
	
	defer telemetry.TrackDuration(ctx, "parts/restock/priorities", time.Now())

	defer telemetry.TrackRequests(ctx, "parts/restock/priorities")

	return p.parts.RestockPriority(ctx)
}

func NewPartDecorator(part *part) *partsDecorator {
	return &partsDecorator{parts: part}

}
