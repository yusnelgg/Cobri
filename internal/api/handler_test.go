package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cobri/cobri/internal/models"
)

func TestHealthCheck(t *testing.T) {
	h := &Handler{}
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	h.HealthCheck(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != "ok" {
		t.Errorf("expected status=ok, got %s", body["status"])
	}
}

func TestRespondJSON(t *testing.T) {
	w := httptest.NewRecorder()
	respondJSON(w, http.StatusCreated, map[string]string{"id": "abc"})

	resp := w.Result()
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("expected application/json, got %s", resp.Header.Get("Content-Type"))
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["id"] != "abc" {
		t.Errorf("expected id=abc, got %s", body["id"])
	}
}

func TestRespondError(t *testing.T) {
	w := httptest.NewRecorder()
	respondError(w, http.StatusBadRequest, "invalid request")

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}

	var body models.APIError
	json.NewDecoder(resp.Body).Decode(&body)
	if body.Code != http.StatusBadRequest {
		t.Errorf("expected code 400, got %d", body.Code)
	}
	if body.Message != "invalid request" {
		t.Errorf("expected 'invalid request', got '%s'", body.Message)
	}
}

func TestIsValidChain(t *testing.T) {
	tests := []struct {
		chain string
		valid bool
	}{
		{"solana", true},
		{"polygon", true},
		{"bsc", true},
		{"ethereum", true},
		{"base", true},
		{"tron", true},
		{"bitcoin", false},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isValidChain(tt.chain)
		if result != tt.valid {
			t.Errorf("isValidChain(%q) = %v, want %v", tt.chain, result, tt.valid)
		}
	}
}

func TestIsValidCurrency(t *testing.T) {
	tests := []struct {
		currency string
		valid    bool
	}{
		{"USDC", true},
		{"USDT", true},
		{"ETH", true},
		{"BTC", false},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isValidCurrency(tt.currency)
		if result != tt.valid {
			t.Errorf("isValidCurrency(%q) = %v, want %v", tt.currency, result, tt.valid)
		}
	}
}
