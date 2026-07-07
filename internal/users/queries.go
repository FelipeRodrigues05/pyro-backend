package users

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Queries struct {
	repo Reader
}

func NewQueries(repo Reader) *Queries {
	return &Queries{repo: repo}
}

func (q *Queries) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	user, err := q.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("users.GetByID: %w", err)
	}

	return user, nil
}

func (q *Queries) GetByEmail(ctx context.Context, email string) (*User, error) {
	user, err := q.repo.FindByEmail(ctx, email)

	if err != nil {
		return nil, fmt.Errorf("users.GetByEmail: %w", err)
	}

	return user, nil
}
