package part

import (
	"context"
	"fmt"
	"sort"

	"github.com/google/uuid"
)

type part struct {
	repo Repository
}

func (p *part) Create(ctx context.Context, part Part) (res Part, err error) {

	part.ID, err = uuid.NewUUID()
	if err != nil {
		return Part{}, fmt.Errorf("failed to generate ID for part")
	}

	if err := part.Validate(); err != nil {
		return Part{}, err
	}

	err = p.repo.Insert(ctx, part)
	if err != nil {
		return Part{}, fmt.Errorf("sorry, something went wrong")
	}

	return part, nil
}

func (p *part) List(ctx context.Context) ([]Part, error) {

	part, err := p.repo.GetAll(ctx)
	if err != nil {
		return []Part{}, fmt.Errorf("sorry, something went wrong")
	}

	return part, nil
}

func (p *part) ReadByCategory(ctx context.Context, category string) ([]Part, error) {

	if category == "" {
		return nil, fmt.Errorf("category was not provided")
	}

	part, err := p.repo.GetByCategory(ctx, category)
	if err != nil {
		return []Part{}, fmt.Errorf("error to get part by category")
	}

	return part, nil
}

func (p *part) Update(ctx context.Context, part Part) (res Part, err error) {

	if err := part.Validate(); err != nil {
		return Part{}, err
	}

	part, err = p.repo.Update(ctx, part)
	if err != nil {
		return Part{}, fmt.Errorf("sorry, something went wrong")
	}

	return part, nil
}

func (p *part) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("id was not provided")

	}

	if err := p.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("sorry, something went wrong")
	}

	return nil

}
func (p *part) RestockPriority(ctx context.Context) ([]RestockPriority, error) {
	var priorities = make([]RestockPriority, 0)

	parts, err := p.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("sorry, something went wrong")
	}

	for _, part := range parts {

		expectedConsumption := part.AverageDailySales * part.LeadTimeDays
		projectedStock := part.CurrentStock - expectedConsumption

		if projectedStock < part.MinimumStock {
			urgencyScore := (part.MinimumStock - projectedStock) * part.CriticalityLevel

			priorities = append(priorities, RestockPriority{
				PartID:            part.ID,
				Name:              part.Name,
				CurrentStock:      part.CurrentStock,
				ProjectedStock:    projectedStock,
				MinimumStock:      part.MinimumStock,
				UrgencyScore:      urgencyScore,
				CriticalityLevel:  part.CriticalityLevel,
				AverageDailySales: part.AverageDailySales,
			})
		}
	}

	sort.Slice(priorities, func(i, j int) bool {
		a, b := priorities[i], priorities[j]

		if a.UrgencyScore != b.UrgencyScore {
			return a.UrgencyScore > b.UrgencyScore
		}
		if a.CriticalityLevel != b.CriticalityLevel {
			return a.CriticalityLevel > b.CriticalityLevel
		}
		if a.AverageDailySales != b.AverageDailySales {
			return a.AverageDailySales > b.AverageDailySales
		}
		return a.Name < b.Name
	})

	return priorities, nil
}

func NewPart(partRepo Repository) *part {
	return &part{repo: partRepo}
}
