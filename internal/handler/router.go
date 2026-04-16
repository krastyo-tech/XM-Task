package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/xm-company-service/internal/auth"
	"github.com/xm-company-service/internal/middleware"
)

func NewRouter(companyHandler *CompanyHandler, authHandler *AuthHandler, jwtManager *auth.JWTManager) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Post("/auth/login", authHandler.Login)

	r.Route("/companies", func(r chi.Router) {
		r.Get("/{id}", companyHandler.Get)

		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtManager))
			r.Post("/", companyHandler.Create)
			r.Patch("/{id}", companyHandler.Patch)
			r.Delete("/{id}", companyHandler.Delete)
		})
	})

	return r
}
