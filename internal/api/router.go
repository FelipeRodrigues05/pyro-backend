package api

import (
	"net/http"
	"time"

	"github.com/feliperodrigues05/pyro-backend/config"
	"github.com/feliperodrigues05/pyro-backend/internal/api/middlewares"
	"github.com/feliperodrigues05/pyro-backend/internal/api/token"
	"github.com/feliperodrigues05/pyro-backend/internal/auth"
	"github.com/feliperodrigues05/pyro-backend/internal/users"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

type Dependencies struct {
	UserActions *users.Actions
	UserQueries *users.Queries

	AuthActions *auth.Actions
	AuthQueries *auth.Queries

	Config       *config.Config
	TokenService *token.TokenService
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(middleware.Compress(5))
	r.Use(middleware.ClientIPFromRemoteAddr)

	r.Get("/health", handleHealth)

	r.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			requestLimit := 5

			if deps.Config.IsLocal() {
				requestLimit = 1000
			}
			r.Use(httprate.LimitBy(requestLimit, time.Minute, func(req *http.Request) (string, error) {
				return httprate.CanonicalizeIP(middleware.GetClientIP(req.Context())), nil
			}))

			r.Route("/auth", func(r chi.Router) {
				authRoutes(deps)(r)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(middlewares.Middleware(deps.TokenService))
			r.Get("/auth/me", handleMe(deps))
		})

	})

	return r
}

func authRoutes(deps Dependencies) func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/register", handleRegister(deps))
		r.Post("/login", handleLogin(deps))
	}
}
