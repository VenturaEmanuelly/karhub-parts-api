package part

import (
	"fmt"

	"github.com/google/uuid"
)

type Part struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	Category          string    `json:"category"`
	CurrentStock      int       `json:"currentStock"`
	MinimumStock      int       `json:"minimumStock"`
	AverageDailySales int       `json:"averageDailySales"`
	LeadTimeDays      int       `json:"leadTimeDays"`
	UnitCost          float64   `json:"unitCost"`
	CriticalityLevel  int       `json:"criticalityLevel"`
}

type RestockPriority struct {
	PartID            uuid.UUID `json:"partId"`
	Name              string    `json:"name"`
	CurrentStock      int       `json:"currentStock"`
	ProjectedStock    int       `json:"projectedStock"`
	MinimumStock      int       `json:"minimumStock"`
	UrgencyScore      int       `json:"urgencyScore"`
	CriticalityLevel  int       `json:"-"`
	AverageDailySales int       `json:"-"`
}

func (p *Part) Validate() error {
	if p.ID == uuid.Nil {
		return fmt.Errorf("uuid was not provided")
	}

	if p.Name == "" {
		return fmt.Errorf("name was not provided")
	}

	if p.Category == "" {
		return fmt.Errorf("category was not provided")
	}

	if p.AverageDailySales < 0 {
		return fmt.Errorf("average daily sales cannot be negative")
	}

	if p.LeadTimeDays < 0 {
		return fmt.Errorf("lead time days cannot be negative")
	}
	
	if p.MinimumStock < 0 {
		return fmt.Errorf("minimum stock cannot be negative")
	}
	
	if p.CriticalityLevel < 1 || p.CriticalityLevel > 5 {
		return fmt.Errorf("criticality level must be between 1 and 5")
	}
	
	if p.CurrentStock < 0 {
		return fmt.Errorf("current stock cannot be negative")
	}
	
	if p.UnitCost < 0 {
		return fmt.Errorf("unit cost cannot be negative")
	}
	return nil
}
