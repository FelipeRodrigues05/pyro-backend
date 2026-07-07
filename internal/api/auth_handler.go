package api

import (
	"errors"
	"net/http"

	"github.com/feliperodrigues05/pyro-backend/internal/auth"
	"github.com/feliperodrigues05/pyro-backend/internal/domain"
	"github.com/feliperodrigues05/pyro-backend/internal/users"
)

func handleRegister(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Email                string `json:"email"`
			Name                 string `json:"name"`
			Password             string `json:"password"`
			PasswordConfirmation string `json:"password_confirmation"`
		}

		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid body")

			return
		}

		token, err := deps.AuthActions.Register(r.Context(), auth.RegisterInput{
			Name:                 body.Name,
			Email:                body.Email,
			Password:             body.Password,
			PasswordConfirmation: body.PasswordConfirmation,
		})

		if err != nil {
			if validationErr, ok := errors.AsType[*domain.ValidationError](err); ok {
				writeError(w, http.StatusBadRequest, validationErr.Error())
				return
			}

			writeError(w, http.StatusInternalServerError, "failed to register")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{"access_token": token})
	}
}

func handleLogin(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}

		token, err := deps.AuthQueries.Login(r.Context(), auth.LoginInput{
			Email:    body.Email,
			Password: body.Password,
		})

		if err != nil {
			if errors.Is(err, domain.ErrInvalidCredentials) {
				writeError(w, http.StatusBadRequest, "invalid email or password")
				return
			}

			if validationErr, ok := errors.AsType[*domain.ValidationError](err); ok {
				writeError(w, http.StatusBadRequest, validationErr.Error())
				return
			}

			writeError(w, http.StatusInternalServerError, "failed to login")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{"access_token": token})
	}
}

func handleMe(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		loggedUser, err := deps.AuthQueries.Me(r.Context())

		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to fetch user")
			return
		}

		writeJSON(w, http.StatusOK, users.ToUserResponse(loggedUser))
	}
}
