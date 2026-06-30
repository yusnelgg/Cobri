package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cobri/cobri/internal/auth"
)

func TestGetMerchantID(t *testing.T) {
	ctx := context.WithValue(context.Background(), MerchantIDKey, "merchant-123")
	id := GetMerchantID(ctx)
	if id != "merchant-123" {
		t.Errorf("expected 'merchant-123', got '%s'", id)
	}
}

func TestGetMerchantIDEmpty(t *testing.T) {
	id := GetMerchantID(context.Background())
	if id != "" {
		t.Errorf("expected empty, got '%s'", id)
	}
}

func TestGetMerchantTier(t *testing.T) {
	ctx := context.WithValue(context.Background(), MerchantTierKey, "business")
	tier := GetMerchantTier(ctx)
	if tier != "business" {
		t.Errorf("expected 'business', got '%s'", tier)
	}
}

func TestGetMerchantTierEmpty(t *testing.T) {
	tier := GetMerchantTier(context.Background())
	if tier != "" {
		t.Errorf("expected empty, got '%s'", tier)
	}
}

func TestGetAPIKey(t *testing.T) {
	ctx := context.WithValue(context.Background(), APIKeyKey, "key-abc-123")
	key := GetAPIKey(ctx)
	if key != "key-abc-123" {
		t.Errorf("expected 'key-abc-123', got '%s'", key)
	}
}

func TestCORS(t *testing.T) {
	handler := CORS(nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ts := httptest.NewServer(handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected Access-Control-Allow-Origin: *")
	}
}

func TestCORSOptions(t *testing.T) {
	handler := CORS(nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ts := httptest.NewServer(handler)
	defer ts.Close()

	req, _ := http.NewRequest("OPTIONS", ts.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected 204, got %d", resp.StatusCode)
	}
}

func TestAuthRequired(t *testing.T) {
	authSvc := auth.New("test-secret-key", 15*time.Minute)
	handler := AuthRequired(authSvc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ts := httptest.NewServer(handler)
	defer ts.Close()

	t.Run("missing header", func(t *testing.T) {
		resp, err := http.Get(ts.URL)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("invalid format", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL, nil)
		req.Header.Set("Authorization", "InvalidFormat")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL, nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("valid token", func(t *testing.T) {
		token, err := authSvc.GenerateAccessToken("merchant-1", "test@test.com", "free")
		if err != nil {
			t.Fatalf("failed to generate token: %v", err)
		}

		req, _ := http.NewRequest("GET", ts.URL, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200, got %d", resp.StatusCode)
		}
	})
}

func TestAPIKeyRequired(t *testing.T) {
	handler := APIKeyRequired(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := GetAPIKey(r.Context())
		if key == "" {
			t.Error("expected api key in context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	ts := httptest.NewServer(handler)
	defer ts.Close()

	t.Run("missing key", func(t *testing.T) {
		resp, err := http.Get(ts.URL)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("with header key", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL, nil)
		req.Header.Set("X-API-Key", "my-api-key")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200, got %d", resp.StatusCode)
		}
	})

	t.Run("with query param key", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "?api_key=query-key")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200, got %d", resp.StatusCode)
		}
	})
}
