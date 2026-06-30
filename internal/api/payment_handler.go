package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/cobri/cobri/internal/middleware"
	"github.com/cobri/cobri/internal/models"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	merchantID := middleware.GetMerchantID(r.Context())
	tier := models.MerchantTier(middleware.GetMerchantTier(r.Context()))

	limits, ok := models.TierLimitsMap[tier]
	if !ok {
		limits = models.TierLimitsMap[models.TierFree]
	}

	var req models.CreatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Amount <= 0 {
		respondError(w, http.StatusBadRequest, "amount must be positive")
		return
	}
	if req.WalletID == "" {
		respondError(w, http.StatusBadRequest, "wallet_id is required")
		return
	}

	count, err := h.db.GetMerchantTxCount(r.Context(), merchantID, time.Now().AddDate(0, -1, 0))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	if limits.MaxTransactions > 0 && count >= limits.MaxTransactions {
		respondError(w, http.StatusPaymentRequired,
			fmt.Sprintf("monthly transaction limit reached (%d). Upgrade your plan.", limits.MaxTransactions))
		return
	}

	wallet, err := h.db.GetWalletByID(r.Context(), req.WalletID)
	if err != nil || wallet == nil || wallet.MerchantID != merchantID {
		respondError(w, http.StatusNotFound, "wallet not found")
		return
	}

	if !limits.MultiChain && wallet.Chain != string(models.ChainSolana) {
		respondError(w, http.StatusPaymentRequired, "multi-chain requires Business plan or higher")
		return
	}

	payment := &models.PaymentIntent{
		MerchantID:    merchantID,
		WalletID:      req.WalletID,
		Amount:        req.Amount,
		Currency:      req.Currency,
		Chain:         wallet.Chain,
		Description:   req.Description,
		WebhookURL:    req.WebhookURL,
		RedirectURL:   req.RedirectURL,
		CustomerEmail: req.CustomerEmail,
		ExpiresAt:     time.Now().UTC().Add(30 * time.Minute),
	}

	if payment.Currency == "" {
		payment.Currency = wallet.Currency
	}

	created, err := h.db.CreatePayment(r.Context(), payment)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create payment")
		return
	}

	respondJSON(w, http.StatusCreated, models.PaymentResponse{
		ID:            created.ID,
		Amount:        created.Amount,
		Currency:      created.Currency,
		Chain:         created.Chain,
		Status:        created.Status,
		WalletAddress: wallet.Address,
		CheckoutURL:   fmt.Sprintf("%s/pay/%s", h.checkoutBaseURL, created.ID),
		Description:   created.Description,
		ExpiresAt:     created.ExpiresAt.Format(time.RFC3339),
		CreatedAt:     created.CreatedAt.Format(time.RFC3339),
	})
}

func (h *Handler) GetPayment(w http.ResponseWriter, r *http.Request) {
	merchantID := middleware.GetMerchantID(r.Context())
	paymentID := chi.URLParam(r, "id")

	payment, err := h.db.GetPaymentByID(r.Context(), paymentID)
	if err != nil || payment == nil {
		respondError(w, http.StatusNotFound, "payment not found")
		return
	}

	if payment.MerchantID != merchantID {
		respondError(w, http.StatusForbidden, "not your payment")
		return
	}

	respondJSON(w, http.StatusOK, payment)
}

func (h *Handler) ListPayments(w http.ResponseWriter, r *http.Request) {
	merchantID := middleware.GetMerchantID(r.Context())

	payments, err := h.db.GetPaymentsByMerchant(r.Context(), merchantID, 50, 0)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}

	if payments == nil {
		payments = []models.PaymentIntent{}
	}

	respondJSON(w, http.StatusOK, payments)
}

func (h *Handler) GetPaymentPublic(w http.ResponseWriter, r *http.Request) {
	paymentID := chi.URLParam(r, "id")

	payment, err := h.db.GetPaymentByID(r.Context(), paymentID)
	if err != nil || payment == nil {
		respondError(w, http.StatusNotFound, "payment not found")
		return
	}

	wallet, err := h.db.GetWalletByID(r.Context(), payment.WalletID)
	if err != nil || wallet == nil {
		respondError(w, http.StatusNotFound, "wallet not found")
		return
	}

	respondJSON(w, http.StatusOK, models.PaymentResponse{
		ID:            payment.ID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Chain:         payment.Chain,
		Status:        payment.Status,
		WalletAddress: wallet.Address,
		CheckoutURL:   "",
		Description:   payment.Description,
		ExpiresAt:     payment.ExpiresAt.Format(time.RFC3339),
		CreatedAt:     payment.CreatedAt.Format(time.RFC3339),
	})
}
