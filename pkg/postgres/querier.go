package postgres

import (
	"context"
	"database/sql"
	"errors"
)

type querier struct {
	db *sql.DB
}

func (d *querier) QueryContext(ctx context.Context, query string, args []any) (*sql.Rows, error) {
	return d.db.QueryContext(ctx, query, args...)

}

func (d *querier) ExecContext(ctx context.Context, query string, args []any) error {

	affectedRows, err := d.db.ExecContext(ctx, query, args...)

	if totalAffected, _ := affectedRows.RowsAffected(); totalAffected == 0 {
		return errors.New("the registry was not found")

	}

	return err
}

func NewQuerier(db *sql.DB) *querier {
	return &querier{db: db}
}
