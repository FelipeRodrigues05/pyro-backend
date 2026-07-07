package users

import (
	"time"

	"github.com/feliperodrigues05/pyro-backend/internal/domain"
	"github.com/google/uuid"
)

type User struct {
	id           uuid.UUID
	name         string
	email        string
	passwordHash string
	createdAt    time.Time
	updatedAt    time.Time
	deletedAt    *time.Time
}

func NewUser(name, email, passwordHash string) (*User, error) {
	if name == "" {
		return nil, &domain.ValidationError{
			Field:   "name",
			Message: "Cannot be null/empty",
		}
	}

	if email == "" {
		return nil, &domain.ValidationError{
			Field:   "email",
			Message: "Cannot be null/empty",
		}
	}

	if passwordHash == "" {
		return nil, &domain.ValidationError{
			Field:   "password",
			Message: "Cannot be null/empty",
		}
	}

	return &User{
		id:           uuid.New(),
		name:         name,
		email:        email,
		passwordHash: passwordHash,
		createdAt:    time.Now(),
		updatedAt:    time.Now(),
		deletedAt:    nil,
	}, nil
}

func (u *User) ID() uuid.UUID        { return u.id }
func (u *User) Name() string         { return u.name }
func (u *User) Email() string        { return u.email }
func (u *User) PasswordHash() string { return u.passwordHash }

func (u *User) CreatedAt() time.Time  { return u.createdAt }
func (u *User) UpdatedAt() time.Time  { return u.updatedAt }
func (u *User) DeletedAt() *time.Time { return u.deletedAt }
