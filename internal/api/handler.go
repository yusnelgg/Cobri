package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/cobri/cobri/internal/auth"
	"github.com/cobri/cobri/internal/db"
	"github.com/cobri/cobri/internal/middleware"
	"github.com/cobri/cobri/internal/models"
)

type DBInterface interface {
	CreateMerchant(ctx context.Context, email, name, passwordHash string) (*models.Merchant, error)
	GetMerchantByEmail(ctx context.Context, email string) (*models.Merchant, error)
	GetMerchantByID(ctx context.Context, id string) (*models.Merchant, error)
	GetMerchantByAPIKey(ctx context.Context, apiKey string) (*models.Merchant, error)
	GetMerchantTxCount(ctx context.Context, id string, since time.Time) (int, error)

	CreateWallet(ctx context.Context, merchantID, address, chain, currency, label string) (*models.Wallet, error)
	GetWalletsByMerchant(ctx context.Context, merchantID string) ([]models.Wallet, error)
	GetWalletByID(ctx context.Context, id string) (*models.Wallet, error)
	GetWalletCount(ctx context.Context, merchantID string) (int, error)

	CreatePayment(ctx context.Context, p *models.PaymentIntent) (*models.PaymentIntent, error)
	GetPaymentByID(ctx context.Context, id string) (*models.PaymentIntent, error)
	GetPaymentsByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]models.PaymentIntent, error)
}

type Handler struct {
	db             DBInterface
	auth           *auth.Service
	checkoutBaseURL string
	webDir          string
}

func NewHandler(database *db.DB, authSvc *auth.Service, checkoutBaseURL, webDir string) *Handler {
	return &Handler{
		db:             database,
		auth:           authSvc,
		checkoutBaseURL: checkoutBaseURL,
		webDir:         webDir,
	}
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	merchantID := r.Context().Value(middleware.MerchantIDKey)

	if id, ok := merchantID.(string); ok {
		merchant, err := h.db.GetMerchantByID(r.Context(), id)
		if err == nil && merchant != nil {
			respondJSON(w, http.StatusOK, merchant)
			return
		}
	}

	respondError(w, http.StatusNotFound, "merchant not found")
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.APIError{
		Code:    status,
		Message: message,
	})
}
