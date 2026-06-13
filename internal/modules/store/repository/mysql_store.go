package repository

import (
	"context"
	"database/sql"
	"fmt"

	"go-cloud-erp/internal/modules/store/domain"
)

// mysqlStoreRepository is the MySQL implementation of domain.Repository.
// Uses standard database/sql — no ORM.
type mysqlStoreRepository struct {
	db *sql.DB
}

// NewMySQLStoreRepository constructs a MySQL-backed store repository.
// Satisfies domain.Repository interface — injected via constructor (DI).
func NewMySQLStoreRepository(db *sql.DB) domain.Repository {
	return &mysqlStoreRepository{db: db}
}

// FindAll retrieves all stores ordered by name.
func (r *mysqlStoreRepository) FindAll(ctx context.Context) ([]domain.Store, error) {
	const query = `
		SELECT id, name, code, type, phone, email, address, city, is_active, created_at, updated_at
		FROM stores
		ORDER BY name ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store repository FindAll: %w", err)
	}
	defer rows.Close()

	stores := make([]domain.Store, 0)
	for rows.Next() {
		var s domain.Store
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Code, &s.Type,
			&s.Phone, &s.Email, &s.Address, &s.City,
			&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("store repository FindAll scan: %w", err)
		}
		stores = append(stores, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store repository FindAll rows: %w", err)
	}
	return stores, nil
}

// FindByID retrieves a single store by its primary key.
func (r *mysqlStoreRepository) FindByID(ctx context.Context, id int64) (*domain.Store, error) {
	const query = `
		SELECT id, name, code, type, phone, email, address, city, is_active, created_at, updated_at
		FROM stores
		WHERE id = ?`

	var s domain.Store
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.Code, &s.Type,
		&s.Phone, &s.Email, &s.Address, &s.City,
		&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // Not found — caller decides how to handle
	}
	if err != nil {
		return nil, fmt.Errorf("store repository FindByID: %w", err)
	}
	return &s, nil
}

// FindByCode retrieves a store by its unique business code (for duplicate checking).
func (r *mysqlStoreRepository) FindByCode(ctx context.Context, code string) (*domain.Store, error) {
	const query = `
		SELECT id, name, code, type, phone, email, address, city, is_active, created_at, updated_at
		FROM stores
		WHERE code = ?`

	var s domain.Store
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&s.ID, &s.Name, &s.Code, &s.Type,
		&s.Phone, &s.Email, &s.Address, &s.City,
		&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store repository FindByCode: %w", err)
	}
	return &s, nil
}

// Create inserts a new store and returns the record with its generated ID.
func (r *mysqlStoreRepository) Create(ctx context.Context, s *domain.Store) (*domain.Store, error) {
	const query = `
		INSERT INTO stores (name, code, type, phone, email, address, city, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(ctx, query,
		s.Name, s.Code, s.Type,
		s.Phone, s.Email, s.Address, s.City,
		s.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("store repository Create: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("store repository Create LastInsertId: %w", err)
	}

	return r.FindByID(ctx, id)
}

// Update modifies an existing store record.
func (r *mysqlStoreRepository) Update(ctx context.Context, s *domain.Store) (*domain.Store, error) {
	const query = `
		UPDATE stores
		SET name = ?, code = ?, type = ?, phone = ?, email = ?, address = ?, city = ?, is_active = ?
		WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query,
		s.Name, s.Code, s.Type,
		s.Phone, s.Email, s.Address, s.City,
		s.IsActive, s.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("store repository Update: %w", err)
	}

	return r.FindByID(ctx, s.ID)
}

// Delete permanently removes a store by ID.
func (r *mysqlStoreRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM stores WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("store repository Delete: %w", err)
	}
	return nil
}
