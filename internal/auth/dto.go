package auth

import "github.com/feliperodrigues05/pyro-backend/internal/domain"

type RegisterInput struct {
	Name                 string
	Email                string
	Password             string
	PasswordConfirmation string
}

type LoginInput struct {
	Email    string
	Password string
}

func (r RegisterInput) Validate() error {
	if r.Name == "" {
		return &domain.ValidationError{Field: "name", Message: "cannot be empty"}
	}
	if r.Email == "" {
		return &domain.ValidationError{Field: "email", Message: "cannot be empty"}
	}
	if r.Password == "" {
		return &domain.ValidationError{Field: "password", Message: "cannot be empty"}
	}
	if r.Password != r.PasswordConfirmation {
		return &domain.ValidationError{Field: "password_confirmation", Message: "passwords do not match"}
	}

	return nil
}

func (l LoginInput) Validate() error {
	if l.Email == "" {
		return &domain.ValidationError{Field: "email", Message: "cannot be empty"}
	}
	if l.Password == "" {
		return &domain.ValidationError{Field: "password", Message: "cannot be empty"}
	}

	return nil
}
