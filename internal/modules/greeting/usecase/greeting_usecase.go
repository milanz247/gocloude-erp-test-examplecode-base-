package usecase

import (
	"context"

	"go-cloud-erp/internal/modules/greeting/domain"
)

// greetingUsecase implements domain.Usecase.
type greetingUsecase struct {
	repo domain.Repository
}

// NewGreetingUsecase constructs a greeting usecase with injected repository.
func NewGreetingUsecase(repo domain.Repository) domain.Usecase {
	return &greetingUsecase{repo: repo}
}

func (u *greetingUsecase) GetGreeting(ctx context.Context) (*domain.Greeting, error) {
	return u.repo.GetGreeting(ctx)
}
