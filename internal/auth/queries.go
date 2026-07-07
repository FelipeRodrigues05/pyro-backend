package auth

import (
	"context"
	"fmt"

	"github.com/feliperodrigues05/pyro-backend/internal/api/middlewares"
	"github.com/feliperodrigues05/pyro-backend/internal/api/token"
	"github.com/feliperodrigues05/pyro-backend/internal/domain"
	"github.com/feliperodrigues05/pyro-backend/internal/users"
	"golang.org/x/crypto/bcrypt"
)

type Queries struct {
	repo   users.Reader
	tokens *token.TokenService
}

func NewQueries(repo users.Reader, tokens *token.TokenService) *Queries {
	return &Queries{repo: repo, tokens: tokens}
}

func (q *Queries) Login(ctx context.Context, input LoginInput) (string, error) {
	if err := input.Validate(); err != nil {
		return "", err
	}
	user, err := q.repo.FindByEmail(ctx, input.Email)

	if err != nil {
		return "", fmt.Errorf("auth.Login: %w", domain.ErrInvalidCredentials)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash()), []byte(input.Password)); err != nil {
		return "", fmt.Errorf("auth.Login: %w", domain.ErrInvalidCredentials)
	}

	tkn, err := q.tokens.GenerateToken(user.ID(), user.Email())

	if err != nil {
		return "", fmt.Errorf("auth.Register: %w", err)
	}

	return tkn, nil
}

// Me
func (q *Queries) Me(ctx context.Context) (*users.User, error) {
	ctxUser, valid := middlewares.UserIDFromContext(ctx)
	if !valid {
		return nil, fmt.Errorf("invalid user id")
	}

	user, err := q.repo.FindByID(ctx, ctxUser)

	if err != nil {
		return nil, fmt.Errorf("failed to find user by id: %w", err)
	}

	return user, nil
}
