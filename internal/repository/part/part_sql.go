package part

import (
	"context"
	entity "karhub/internal/usecase/part"
	"log"
	"time"

	"github.com/google/uuid"
)

type repo struct {
	repoSql Querier
}

func (r *repo) Insert(ctx context.Context, part entity.Part) error {

	return r.repoSql.ExecContext(ctx, `
	INSERT INTO parts (id, name, category, current_stock, minimum_stock, average_daily_sales, lead_time_days, unit_cost, criticality_level)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		[]any{part.ID, part.Name, part.Category, part.CurrentStock, part.MinimumStock, part.AverageDailySales, part.LeadTimeDays, part.UnitCost, part.CriticalityLevel})

}

func (r *repo) GetAll(ctx context.Context) ([]entity.Part, error) {

	start := time.Now()
	log.Println("[REPO] Iniciando query GetAll no banco...")

	rows, err := r.repoSql.QueryContext(ctx, `
	SELECT id, name, category, current_stock, minimum_stock, average_daily_sales, lead_time_days, unit_cost, criticality_level
	FROM parts`, nil)

	log.Printf("[REPO] Banco respondeu em: %v\n", time.Since(start))

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var parts []entity.Part
	for rows.Next() {
		var p entity.Part
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.CurrentStock, &p.MinimumStock, &p.AverageDailySales, &p.LeadTimeDays, &p.UnitCost, &p.CriticalityLevel); err != nil {
			return nil, err
		}

		parts = append(parts, p)
	}


	log.Printf("[REPO] Banco respondeu em: %v\n", time.Since(start))
	return parts, nil
}

func (r *repo) GetByCategory(ctx context.Context, category string) ([]entity.Part, error) {
	rows, err := r.repoSql.QueryContext(ctx, `
		SELECT id, name, category, current_stock, minimum_stock, average_daily_sales, lead_time_days, unit_cost, criticality_level
		FROM parts 
		WHERE category = $1`, []any{category})

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var parts []entity.Part
	for rows.Next() {
		var p entity.Part
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.CurrentStock, &p.MinimumStock, &p.AverageDailySales, &p.LeadTimeDays, &p.UnitCost, &p.CriticalityLevel); err != nil {
			return nil, err
		}

		parts = append(parts, p)
	}

	return parts, nil
}

func (r *repo) Update(ctx context.Context, part entity.Part) (entity.Part, error) {
	err := r.repoSql.ExecContext(ctx, `
		UPDATE parts 
		SET name=$2, category=$3, current_stock=$4, minimum_stock=$5, average_daily_sales=$6, lead_time_days=$7, unit_cost=$8, criticality_level=$9 
		WHERE id=$1`, []any{
		part.ID,
		part.Name,
		part.Category,
		part.CurrentStock,
		part.MinimumStock,
		part.AverageDailySales,
		part.LeadTimeDays,
		part.UnitCost,
		part.CriticalityLevel,
	})

	if err != nil {
		return entity.Part{}, err
	}

	return part, nil
}

func (r *repo) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.repoSql.ExecContext(ctx, `DELETE FROM parts WHERE id = $1`, []any{id})
	return err
}

func NewRepo(pg Querier) *repo {
	return &repo{repoSql: pg}
}
