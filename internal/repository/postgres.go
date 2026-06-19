package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"kursach_cars/internal/domain"
)

type postgresCarRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresCarRepo(pool *pgxpool.Pool) CarRepository {
	return &postgresCarRepo{pool: pool}
}

func (r *postgresCarRepo) GetByID(ctx context.Context, id int64) (domain.Car, error) {
	var car domain.Car

	err := r.pool.QueryRow(ctx, `
		SELECT id, production_line_id, model, body_type, engine_type, color,
		       manufacture_year, vin, status, created_at, updated_at
		FROM cars
		WHERE id = $1`, id,
	).Scan(
		&car.ID,
		&car.ProductionLineID,
		&car.Model,
		&car.BodyType,
		&car.EngineType,
		&car.Color,
		&car.ManufactureYear,
		&car.VIN,
		&car.Status,
		&car.CreatedAt,
		&car.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Car{}, domain.ErrNotFound
		}
		return domain.Car{}, fmt.Errorf("query car by id: %w", err)
	}

	return car, nil
}

func (r *postgresCarRepo) List(ctx context.Context, filter domain.CarFilter) ([]domain.Car, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := `
		SELECT id, production_line_id, model, body_type, engine_type, color,
		       manufacture_year, vin, status, created_at, updated_at
		FROM cars
		WHERE 1=1`
	args := []any{}
	argIdx := 1

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (model ILIKE $%d OR vin ILIKE $%d OR color ILIKE $%d)", argIdx, argIdx, argIdx)
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}

	query += " ORDER BY created_at DESC"
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query cars: %w", err)
	}
	defer rows.Close()

	cars, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Car])
	if err != nil {
		return nil, fmt.Errorf("scan cars: %w", err)
	}
	if cars == nil {
		cars = []domain.Car{}
	}

	return cars, nil
}

func (r *postgresCarRepo) Create(ctx context.Context, input domain.CreateCarInput) (domain.Car, error) {
	var car domain.Car

	err := r.pool.QueryRow(ctx, `
		INSERT INTO cars (production_line_id, model, body_type, engine_type, color,
		                  manufacture_year, vin, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE(NULLIF($8, ''), 'assembled'))
		RETURNING id, production_line_id, model, body_type, engine_type, color,
		          manufacture_year, vin, status, created_at, updated_at`,
		input.ProductionLineID,
		input.Model,
		input.BodyType,
		input.EngineType,
		input.Color,
		input.ManufactureYear,
		input.VIN,
		input.Status,
	).Scan(
		&car.ID,
		&car.ProductionLineID,
		&car.Model,
		&car.BodyType,
		&car.EngineType,
		&car.Color,
		&car.ManufactureYear,
		&car.VIN,
		&car.Status,
		&car.CreatedAt,
		&car.UpdatedAt,
	)

	if err != nil {
		return domain.Car{}, mapPostgresError(err, "insert car")
	}

	return car, nil
}

func (r *postgresCarRepo) Update(ctx context.Context, id int64, input domain.UpdateCarInput) (domain.Car, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Car{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cars WHERE id = $1)`, id).Scan(&exists)
	if err != nil {
		return domain.Car{}, fmt.Errorf("check car exists: %w", err)
	}
	if !exists {
		return domain.Car{}, domain.ErrNotFound
	}

	var car domain.Car
	err = tx.QueryRow(ctx, `
		UPDATE cars
		SET production_line_id = COALESCE($1, production_line_id),
		    model              = COALESCE($2, model),
		    body_type          = COALESCE($3, body_type),
		    engine_type        = COALESCE($4, engine_type),
		    color              = COALESCE($5, color),
		    manufacture_year   = COALESCE($6, manufacture_year),
		    vin                = COALESCE($7, vin),
		    status             = COALESCE($8, status),
		    updated_at         = NOW()
		WHERE id = $9
		RETURNING id, production_line_id, model, body_type, engine_type, color,
		          manufacture_year, vin, status, created_at, updated_at`,
		input.ProductionLineID,
		input.Model,
		input.BodyType,
		input.EngineType,
		input.Color,
		input.ManufactureYear,
		input.VIN,
		input.Status,
		id,
	).Scan(
		&car.ID,
		&car.ProductionLineID,
		&car.Model,
		&car.BodyType,
		&car.EngineType,
		&car.Color,
		&car.ManufactureYear,
		&car.VIN,
		&car.Status,
		&car.CreatedAt,
		&car.UpdatedAt,
	)

	if err != nil {
		return domain.Car{}, mapPostgresError(err, "update car")
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Car{}, fmt.Errorf("commit tx: %w", err)
	}

	return car, nil
}

func (r *postgresCarRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM cars WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete car: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type postgresProductionLineRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresProductionLineRepo(pool *pgxpool.Pool) ProductionLineRepository {
	return &postgresProductionLineRepo{pool: pool}
}

func (r *postgresProductionLineRepo) List(ctx context.Context) ([]domain.ProductionLine, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, workshop, created_at
		FROM production_lines
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query production lines: %w", err)
	}
	defer rows.Close()

	lines, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.ProductionLine])
	if err != nil {
		return nil, fmt.Errorf("scan production lines: %w", err)
	}
	if lines == nil {
		lines = []domain.ProductionLine{}
	}

	return lines, nil
}

func mapPostgresError(err error, operation string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrDuplicateVIN
		case "23503":
			return domain.ErrProductionLineNotFound
		}
	}
	return fmt.Errorf("%s: %w", operation, err)
}
