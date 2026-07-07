package auth

import (
	"context"
	"fmt"

	"github.com/feliperodrigues05/pyro-backend/internal/api/token"
	"github.com/feliperodrigues05/pyro-backend/internal/users"
	"golang.org/x/crypto/bcrypt"
)

type Actions struct {
	repo   users.Writer
	tokens *token.TokenService
}

func NewActions(repo users.Writer, tokens *token.TokenService) *Actions {
	return &Actions{
		repo:   repo,
		tokens: tokens,
	}
}

func (a *Actions) Register(ctx context.Context, input RegisterInput) (string, error) {
	if err := input.Validate(); err != nil {
		return "", err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("auth.Register: %w", err)
	}

	user, err := users.NewUser(input.Name, input.Email, string(hashedPassword))

	if err != nil {
		return "", err
	}

	if err := a.repo.Save(ctx, user); err != nil {
		return "", fmt.Errorf("auth.Register: %w", err)
	}

	tkn, err := a.tokens.GenerateToken(user.ID(), user.Email())

	if err != nil {
		return "", fmt.Errorf("auth.Register: %w", err)
	}

	return tkn, nil
}
