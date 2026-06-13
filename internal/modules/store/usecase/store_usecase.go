package usecase

import (
	"context"
	"errors"
	"fmt"

	"go-cloud-erp/internal/modules/store/domain"
)

// storeUsecase implements domain.Usecase.
// All business rules live here — the handler and repository are kept ignorant of each other.
type storeUsecase struct {
	repo domain.Repository
}

// NewStoreUsecase constructs a store usecase with an injected repository (DI).
func NewStoreUsecase(repo domain.Repository) domain.Usecase {
	return &storeUsecase{repo: repo}
}

// GetAll returns the full list of stores.
func (u *storeUsecase) GetAll(ctx context.Context) ([]domain.Store, error) {
	stores, err := u.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase GetAll: %w", err)
	}
	return stores, nil
}

// GetByID fetches a single store by ID, returning a typed error if not found.
func (u *storeUsecase) GetByID(ctx context.Context, id int64) (*domain.Store, error) {
	s, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("usecase GetByID: %w", err)
	}
	if s == nil {
		return nil, ErrStoreNotFound
	}
	return s, nil
}

// Create validates business rules and persists a new store.
func (u *storeUsecase) Create(ctx context.Context, req domain.CreateStoreRequest) (*domain.Store, error) {
	// Business Rule: store code must be unique across the system
	existing, err := u.repo.FindByCode(ctx, req.Code)
	if err != nil {
		return nil, fmt.Errorf("usecase Create check code: %w", err)
	}
	if existing != nil {
		return nil, ErrStoreCodeAlreadyExists
	}

	s := &domain.Store{
		Name:     req.Name,
		Code:     req.Code,
		Type:     req.Type,
		Phone:    req.Phone,
		Email:    req.Email,
		Address:  req.Address,
		City:     req.City,
		IsActive: true, // new stores are active by default
	}

	created, err := u.repo.Create(ctx, s)
	if err != nil {
		return nil, fmt.Errorf("usecase Create persist: %w", err)
	}
	return created, nil
}

// Update validates and applies changes to an existing store.
func (u *storeUsecase) Update(ctx context.Context, id int64, req domain.UpdateStoreRequest) (*domain.Store, error) {
	// Business Rule: store must exist
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("usecase Update find: %w", err)
	}
	if existing == nil {
		return nil, ErrStoreNotFound
	}

	// Business Rule: if code changed, new code must also be unique
	if req.Code != existing.Code {
		codeOwner, err := u.repo.FindByCode(ctx, req.Code)
		if err != nil {
			return nil, fmt.Errorf("usecase Update check code: %w", err)
		}
		if codeOwner != nil && codeOwner.ID != id {
			return nil, ErrStoreCodeAlreadyExists
		}
	}

	existing.Name     = req.Name
	existing.Code     = req.Code
	existing.Type     = req.Type
	existing.Phone    = req.Phone
	existing.Email    = req.Email
	existing.Address  = req.Address
	existing.City     = req.City
	existing.IsActive = req.IsActive

	updated, err := u.repo.Update(ctx, existing)
	if err != nil {
		return nil, fmt.Errorf("usecase Update persist: %w", err)
	}
	return updated, nil
}

// Delete removes a store by ID.
func (u *storeUsecase) Delete(ctx context.Context, id int64) error {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("usecase Delete find: %w", err)
	}
	if existing == nil {
		return ErrStoreNotFound
	}
	return u.repo.Delete(ctx, id)
}

// — Sentinel errors (typed, comparable) ————————————————————————————————————

var (
	ErrStoreNotFound        = errors.New("store not found")
	ErrStoreCodeAlreadyExists = errors.New("store code already exists")
)
