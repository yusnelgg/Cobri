package api

import (
	"net/http"

	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/cobri/cobri/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) Router() *chi.Mux {
	r := chi.NewRouter()

	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.CORS(nil))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", h.HealthCheck)

		r.Post("/auth/register", h.Register)
		r.Post("/auth/login", h.Login)

		r.Route("/payments/public/{id}", func(r chi.Router) {
			r.Get("/", h.GetPaymentPublic)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired(h.auth))

			r.Get("/me", h.Me)

			r.Route("/wallets", func(r chi.Router) {
				r.Post("/", h.CreateWallet)
				r.Get("/", h.ListWallets)
			})

			r.Route("/payments", func(r chi.Router) {
				r.Post("/", h.CreatePayment)
				r.Get("/", h.ListPayments)
				r.Get("/{id}", h.GetPayment)
			})
		})
	})

	r.Get("/pay/*", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, h.webDir+"/checkout.html")
	})
	r.Get("/pay", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, h.webDir+"/checkout.html")
	})

	return r
}
