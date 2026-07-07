package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	usersdb "github.com/feliperodrigues05/pyro-backend/internal/db"
	"github.com/feliperodrigues05/pyro-backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBRepository struct {
	q *usersdb.Queries
}

func NewDBRepository(pool *pgxpool.Pool) *DBRepository {
	return &DBRepository{q: usersdb.New(pool)}
}

var _ Repository = (*DBRepository)(nil)

func (r *DBRepository) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	row, err := r.q.GetUserByID(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("users.FindByID: %w", domain.ErrNotFound)
		}

		return nil, fmt.Errorf("users.FindByID: %w", err)
	}

	return fromRow(row), nil
}

func (r *DBRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("users.FindByEmail: %w", domain.ErrNotFound)
		}

		return nil, fmt.Errorf("users.FindByEmail: %w", err)
	}

	return fromRow(row), nil
}

func (r *DBRepository) Save(ctx context.Context, user *User) error {
	row, err := r.q.CreateUser(ctx, usersdb.CreateUserParams{
		Name:     user.name,
		Email:    user.email,
		Password: user.passwordHash,
	})

	if err != nil {
		return fmt.Errorf("users.Save: %w", err)
	}

	user.id = row.ID
	user.createdAt = row.CreatedAt.Time
	user.updatedAt = row.UpdatedAt.Time

	return nil
}

func (r *DBRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("users.Delete: %w", err)
	}
	return nil
}

// --- Conversão row → entidade ---

func fromRow(row usersdb.Users) *User {
	var deletedAt *time.Time
	if row.DeletedAt.Valid {
		t := row.DeletedAt.Time
		deletedAt = &t
	}

	return &User{
		id:           row.ID,
		email:        row.Email,
		passwordHash: row.Password,
		name:         row.Name,
		createdAt:    row.CreatedAt.Time,
		updatedAt:    row.UpdatedAt.Time,
		deletedAt:    deletedAt,
	}
}
