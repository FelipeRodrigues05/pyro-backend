package users

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Actions struct {
	repo Writer
}

func NewActions(repo Writer) *Actions {
	return &Actions{repo: repo}
}

type CreateUserInput struct {
	Name         string
	Email        string
	PasswordHash string
}

func (a *Actions) Save(ctx context.Context, input CreateUserInput) (*User, error) {
	user, err := NewUser(input.Name, input.Email, input.PasswordHash)

	if err != nil {
		return nil, fmt.Errorf("users.Register: %w", err)
	}

	if err := a.repo.Save(ctx, user); err != nil {
		return nil, fmt.Errorf("users.Register: %w", err)
	}

	return user, nil
}

func (a *Actions) Delete(ctx context.Context, id uuid.UUID) error {
	if err := a.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("users.Delete: %w", err)
	}

	return nil
}
