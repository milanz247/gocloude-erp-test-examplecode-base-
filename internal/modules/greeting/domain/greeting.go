package domain

import "context"

// Greeting is the core domain entity for the greeting module.
type Greeting struct {
	Message   string
	Timestamp string
}

// Repository defines the data-access contract (Dependency Inversion Principle).
type Repository interface {
	GetGreeting(ctx context.Context) (*Greeting, error)
}

// Usecase defines the business-logic contract.
type Usecase interface {
	GetGreeting(ctx context.Context) (*Greeting, error)
}
