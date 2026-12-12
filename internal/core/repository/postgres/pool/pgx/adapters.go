package core_pgx_pool

import (
	"errors"
	"fmt"

	core_postgres_pool "github.com/AzhigovAli/go-todoapp/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const pgxViolatesForeignKeyErrorCode = "23503"

type pgxRows struct {
	pgx.Rows
}

func (r pgxRows) Scan(dest ...any) error {
	return mapErrors(r.Rows.Scan(dest...))
}

func (r pgxRows) Err() error {
	return mapErrors(r.Rows.Err())
}

type pgxRow struct {
	pgx.Row
}

func (r pgxRow) Scan(dest ...any) error {
	return mapErrors(r.Row.Scan(dest...))
}

type pgxCommandTag struct {
	pgconn.CommandTag
}

func mapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return core_postgres_pool.ErrNoRows
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgxViolatesForeignKeyErrorCode {
		return fmt.Errorf("%v: %w", err, core_postgres_pool.ErrViolatesForeignKey)
	}

	return fmt.Errorf("%v: %w", err, core_postgres_pool.ErrUnknown)
}
