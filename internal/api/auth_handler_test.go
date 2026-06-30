package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cobri/cobri/internal/auth"
	"github.com/cobri/cobri/internal/models"
)

type mockDBAuth struct {
	createMerchantFn func(ctx context.Context, email, name, hash string) (*models.Merchant, error)
	getByEmailFn     func(ctx context.Context, email string) (*models.Merchant, error)
}

func (m *mockDBAuth) CreateMerchant(ctx context.Context, email, name, hash string) (*models.Merchant, error) {
	return m.createMerchantFn(ctx, email, name, hash)
}

func (m *mockDBAuth) GetMerchantByEmail(ctx context.Context, email string) (*models.Merchant, error) {
	return m.getByEmailFn(ctx, email)
}

func (m *mockDBAuth) GetMerchantByID(ctx context.Context, id string) (*models.Merchant, error) {
	return nil, nil
}

func (m *mockDBAuth) GetMerchantByAPIKey(ctx context.Context, apiKey string) (*models.Merchant, error) {
	return nil, nil
}

func (m *mockDBAuth) GetMerchantTxCount(ctx context.Context, id string, since time.Time) (int, error) {
	return 0, nil
}

func (m *mockDBAuth) CreateWallet(ctx context.Context, merchantID, address, chain, currency, label string) (*models.Wallet, error) {
	return nil, nil
}

func (m *mockDBAuth) GetWalletsByMerchant(ctx context.Context, merchantID string) ([]models.Wallet, error) {
	return nil, nil
}

func (m *mockDBAuth) GetWalletByID(ctx context.Context, id string) (*models.Wallet, error) {
	return nil, nil
}

func (m *mockDBAuth) GetWalletCount(ctx context.Context, merchantID string) (int, error) {
	return 0, nil
}

func (m *mockDBAuth) CreatePayment(ctx context.Context, p *models.PaymentIntent) (*models.PaymentIntent, error) {
	return nil, nil
}

func (m *mockDBAuth) GetPaymentByID(ctx context.Context, id string) (*models.PaymentIntent, error) {
	return nil, nil
}

func (m *mockDBAuth) GetPaymentsByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]models.PaymentIntent, error) {
	return nil, nil
}

func TestRegister(t *testing.T) {
	authSvc := auth.New("test-secret", 15*time.Minute)
	mock := &mockDBAuth{
		getByEmailFn: func(ctx context.Context, email string) (*models.Merchant, error) { return nil, nil },
		createMerchantFn: func(ctx context.Context, email, name, hash string) (*models.Merchant, error) {
			return &models.Merchant{
				ID:    "merchant-1",
				Email: email,
				Name:  name,
				Tier:  "free",
				APIKey: "api-key-1",
			}, nil
		},
	}

	h := &Handler{db: mock, auth: authSvc}

	body := `{"email":"test@test.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Register(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}

	var authResp models.AuthResponse
	json.NewDecoder(resp.Body).Decode(&authResp)
	if authResp.AccessToken == "" {
		t.Error("expected access_token")
	}
	if authResp.Merchant.Email != "test@test.com" {
		t.Errorf("expected email test@test.com, got %s", authResp.Merchant.Email)
	}
}

func TestRegisterMissingFields(t *testing.T) {
	h := &Handler{}

	tests := []struct {
		name string
		body string
	}{
		{"empty email", `{"email":"","password":"password123"}`},
		{"empty password", `{"email":"test@test.com","password":""}`},
		{"short password", `{"email":"test@test.com","password":"1234567"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/auth/register", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.Register(w, req)

			resp := w.Result()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestRegisterConflict(t *testing.T) {
	authSvc := auth.New("test-secret", 15*time.Minute)
	mock := &mockDBAuth{
		getByEmailFn: func(ctx context.Context, email string) (*models.Merchant, error) {
			return &models.Merchant{Email: email}, nil
		},
	}

	h := &Handler{db: mock, auth: authSvc}

	body := `{"email":"existing@test.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Register(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected 409, got %d", resp.StatusCode)
	}
}

func TestLogin(t *testing.T) {
	authSvc := auth.New("test-secret", 15*time.Minute)
	hash, _ := authSvc.HashPassword("password123")

	mock := &mockDBAuth{
		getByEmailFn: func(ctx context.Context, email string) (*models.Merchant, error) {
			return &models.Merchant{
				ID:       "merchant-1",
				Email:    email,
				Password: hash,
				Active:   true,
				APIKey:   "api-key-1",
			}, nil
		},
	}

	h := &Handler{db: mock, auth: authSvc}

	body := `{"email":"test@test.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Login(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var authResp models.AuthResponse
	json.NewDecoder(resp.Body).Decode(&authResp)
	if authResp.AccessToken == "" {
		t.Error("expected access_token")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	authSvc := auth.New("test-secret", 15*time.Minute)
	hash, _ := authSvc.HashPassword("correct-password")

	mock := &mockDBAuth{
		getByEmailFn: func(ctx context.Context, email string) (*models.Merchant, error) {
			return &models.Merchant{
				ID:       "merchant-1",
				Email:    email,
				Password: hash,
				Active:   true,
			}, nil
		},
	}

	h := &Handler{db: mock, auth: authSvc}

	t.Run("wrong password", func(t *testing.T) {
		body := `{"email":"test@test.com","password":"wrong-password"}`
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.Login(w, req)

		resp := w.Result()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("deactivated account", func(t *testing.T) {
		mock2 := &mockDBAuth{
			getByEmailFn: func(ctx context.Context, email string) (*models.Merchant, error) {
				return &models.Merchant{
					ID:       "merchant-1",
					Email:    email,
					Password: hash,
					Active:   false,
				}, nil
			},
		}
		h2 := &Handler{db: mock2, auth: authSvc}
		body := `{"email":"test@test.com","password":"correct-password"}`
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h2.Login(w, req)

		resp := w.Result()
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403, got %d", resp.StatusCode)
		}
	})
}
