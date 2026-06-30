package api

import (
	"encoding/json"
	"net/http"

	"github.com/cobri/cobri/internal/models"
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	if len(req.Password) < 8 {
		respondError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	existing, err := h.db.GetMerchantByEmail(r.Context(), req.Email)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	if existing != nil {
		respondError(w, http.StatusConflict, "email already registered")
		return
	}

	hash, err := h.auth.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	merchant, err := h.db.CreateMerchant(r.Context(), req.Email, req.Email, hash)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create merchant")
		return
	}

	accessToken, err := h.auth.GenerateAccessToken(merchant.ID, merchant.Email, merchant.Tier)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	refreshToken, _ := h.auth.GenerateRefreshToken()

	respondJSON(w, http.StatusCreated, models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Merchant:     *merchant,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	merchant, err := h.db.GetMerchantByEmail(r.Context(), req.Email)
	if err != nil || merchant == nil {
		respondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if !h.auth.VerifyPassword(req.Password, merchant.Password) {
		respondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if !merchant.Active {
		respondError(w, http.StatusForbidden, "account is deactivated")
		return
	}

	accessToken, err := h.auth.GenerateAccessToken(merchant.ID, merchant.Email, merchant.Tier)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	refreshToken, _ := h.auth.GenerateRefreshToken()

	respondJSON(w, http.StatusOK, models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Merchant:     *merchant,
	})
}
