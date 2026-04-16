package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xm-company-service/internal/domain"
)

const uniqueViolationCode = "23505"

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS companies (
		id                  UUID PRIMARY KEY,
		name                VARCHAR(15) NOT NULL UNIQUE,
		description         VARCHAR(3000) DEFAULT '',
		amount_of_employees INTEGER NOT NULL DEFAULT 0,
		registered          BOOLEAN NOT NULL DEFAULT false,
		type                VARCHAR(50) NOT NULL,
		created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_companies_name ON companies (name);`

	_, err := r.pool.Exec(ctx, query)
	return err
}

func (r *PostgresRepository) Create(ctx context.Context, company *domain.Company) error {
	query := `
		INSERT INTO companies (id, name, description, amount_of_employees, registered, type)
		VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.pool.Exec(ctx, query,
		company.ID,
		company.Name,
		company.Description,
		company.AmountOfEmployees,
		company.Registered,
		string(company.Type),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("inserting company: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	query := `
		SELECT id, name, description, amount_of_employees, registered, type
		FROM companies WHERE id = $1`

	var c domain.Company
	var companyType string
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Description, &c.AmountOfEmployees, &c.Registered, &companyType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("querying company: %w", err)
	}
	c.Type = domain.CompanyType(companyType)
	return &c, nil
}

func (r *PostgresRepository) Patch(ctx context.Context, id uuid.UUID, input *domain.PatchCompanyInput) (*domain.Company, error) {
	setClauses := make([]string, 0)
	args := make([]interface{}, 0)
	argIdx := 1

	if input.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *input.Name)
		argIdx++
	}
	if input.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *input.Description)
		argIdx++
	}
	if input.AmountOfEmployees != nil {
		setClauses = append(setClauses, fmt.Sprintf("amount_of_employees = $%d", argIdx))
		args = append(args, *input.AmountOfEmployees)
		argIdx++
	}
	if input.Registered != nil {
		setClauses = append(setClauses, fmt.Sprintf("registered = $%d", argIdx))
		args = append(args, *input.Registered)
		argIdx++
	}
	if input.Type != nil {
		setClauses = append(setClauses, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, string(*input.Type))
		argIdx++
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE companies SET %s
		WHERE id = $%d
		RETURNING id, name, description, amount_of_employees, registered, type`,
		strings.Join(setClauses, ", "), argIdx,
	)

	var c domain.Company
	var companyType string
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&c.ID, &c.Name, &c.Description, &c.AmountOfEmployees, &c.Registered, &companyType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return nil, domain.ErrAlreadyExists
		}
		return nil, fmt.Errorf("patching company: %w", err)
	}
	c.Type = domain.CompanyType(companyType)
	return &c, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM companies WHERE id = $1`

	ct, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deleting company: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
