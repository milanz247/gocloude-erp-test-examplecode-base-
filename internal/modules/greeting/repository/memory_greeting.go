package repository

import (
	"context"
	"time"

	"go-cloud-erp/internal/modules/greeting/domain"
)

// memoryGreetingRepository is an in-memory implementation of domain.Repository.
// It satisfies the Dependency Inversion Principle — the usecase only knows the interface.
type memoryGreetingRepository struct{}

// NewMemoryGreetingRepository constructs an in-memory greeting repository.
func NewMemoryGreetingRepository() domain.Repository {
	return &memoryGreetingRepository{}
}

func (r *memoryGreetingRepository) GetGreeting(ctx context.Context) (*domain.Greeting, error) {
	return &domain.Greeting{
		Message:   "Hello from Go Cloud ERP! 🚀",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}, nil
}
