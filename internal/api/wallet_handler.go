package api

import (
	"encoding/json"
	"net/http"

	"github.com/cobri/cobri/internal/middleware"
	"github.com/cobri/cobri/internal/models"
)

type createWalletRequest struct {
	Address  string `json:"address"`
	Chain    string `json:"chain"`
	Currency string `json:"currency"`
	Label    string `json:"label"`
}

func (h *Handler) CreateWallet(w http.ResponseWriter, r *http.Request) {
	merchantID := middleware.GetMerchantID(r.Context())
	tier := models.MerchantTier(middleware.GetMerchantTier(r.Context()))

	limits, ok := models.TierLimitsMap[tier]
	if !ok {
		limits = models.TierLimitsMap[models.TierFree]
	}

	count, err := h.db.GetWalletCount(r.Context(), merchantID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}

	if limits.MaxWallets > 0 && count >= limits.MaxWallets {
		respondError(w, http.StatusPaymentRequired,
			"wallet limit reached for your plan. Upgrade to add more wallets.")
		return
	}

	var req createWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Address == "" || req.Chain == "" || req.Currency == "" {
		respondError(w, http.StatusBadRequest, "address, chain, and currency are required")
		return
	}

	if !isValidChain(req.Chain) {
		respondError(w, http.StatusBadRequest, "invalid chain")
		return
	}
	if !isValidCurrency(req.Currency) {
		respondError(w, http.StatusBadRequest, "invalid currency")
		return
	}

	wallet, err := h.db.CreateWallet(r.Context(), merchantID, req.Address, req.Chain, req.Currency, req.Label)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create wallet")
		return
	}

	respondJSON(w, http.StatusCreated, wallet)
}

func (h *Handler) ListWallets(w http.ResponseWriter, r *http.Request) {
	merchantID := middleware.GetMerchantID(r.Context())

	wallets, err := h.db.GetWalletsByMerchant(r.Context(), merchantID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}

	if wallets == nil {
		wallets = []models.Wallet{}
	}

	respondJSON(w, http.StatusOK, wallets)
}

func isValidChain(chain string) bool {
	valid := map[string]bool{
		"solana": true, "polygon": true, "bsc": true,
		"ethereum": true, "base": true, "tron": true,
	}
	return valid[chain]
}

func isValidCurrency(currency string) bool {
	valid := map[string]bool{
		"USDC": true, "USDT": true, "ETH": true,
	}
	return valid[currency]
}
