package domain

import (
	"context"
	"time"
)

// StoreType represents whether a location is a branch or warehouse.
type StoreType string

const (
	StoreTypeBranch    StoreType = "branch"
	StoreTypeWarehouse StoreType = "warehouse"
)

// Store is the core domain entity for a business location.
type Store struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Type      StoreType `json:"type"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Address   string    `json:"address"`
	City      string    `json:"city"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateStoreRequest is the DTO for creating a new store.
type CreateStoreRequest struct {
	Name    string    `json:"name"    binding:"required,min=2,max=150"`
	Code    string    `json:"code"    binding:"required,min=2,max=20"`
	Type    StoreType `json:"type"    binding:"required,oneof=branch warehouse"`
	Phone   string    `json:"phone"`
	Email   string    `json:"email"   binding:"omitempty,email"`
	Address string    `json:"address"`
	City    string    `json:"city"`
}

// UpdateStoreRequest is the DTO for updating an existing store.
type UpdateStoreRequest struct {
	Name     string    `json:"name"     binding:"required,min=2,max=150"`
	Code     string    `json:"code"     binding:"required,min=2,max=20"`
	Type     StoreType `json:"type"     binding:"required,oneof=branch warehouse"`
	Phone    string    `json:"phone"`
	Email    string    `json:"email"    binding:"omitempty,email"`
	Address  string    `json:"address"`
	City     string    `json:"city"`
	IsActive bool      `json:"is_active"`
}

// Repository defines the data-access contract (Dependency Inversion Principle).
// Any concrete implementation (MySQL, Postgres, in-memory) MUST satisfy this interface.
type Repository interface {
	FindAll(ctx context.Context) ([]Store, error)
	FindByID(ctx context.Context, id int64) (*Store, error)
	FindByCode(ctx context.Context, code string) (*Store, error)
	Create(ctx context.Context, s *Store) (*Store, error)
	Update(ctx context.Context, s *Store) (*Store, error)
	Delete(ctx context.Context, id int64) error
}

// Usecase defines the business-logic contract.
type Usecase interface {
	GetAll(ctx context.Context) ([]Store, error)
	GetByID(ctx context.Context, id int64) (*Store, error)
	Create(ctx context.Context, req CreateStoreRequest) (*Store, error)
	Update(ctx context.Context, id int64, req UpdateStoreRequest) (*Store, error)
	Delete(ctx context.Context, id int64) error
}
