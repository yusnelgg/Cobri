package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/cobri/cobri/internal/config"
	"github.com/cobri/cobri/internal/db"
	"github.com/cobri/cobri/internal/models"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

type Dispatcher struct {
	db      *db.DB
	nc      *nats.Conn
	cfg     config.WebhookConfig
	client  *http.Client
}

func NewDispatcher(database *db.DB, nc *nats.Conn, cfg config.WebhookConfig) *Dispatcher {
	return &Dispatcher{
		db: database,
		nc: nc,
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  false,
			},
		},
	}
}

func (d *Dispatcher) Start(ctx context.Context) {
	log.Println("[webhook] dispatcher starting...")

	sub, err := d.nc.QueueSubscribe("webhook.>", "webhook-workers", func(msg *nats.Msg) {
		d.handleWebhookMessage(ctx, msg)
	})
	if err != nil {
		log.Fatalf("[webhook] failed to subscribe: %v", err)
	}
	defer sub.Unsubscribe()

	<-ctx.Done()
	log.Println("[webhook] dispatcher stopped")
}

func (d *Dispatcher) handleWebhookMessage(ctx context.Context, msg *nats.Msg) {
	var payload models.WebhookPayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		log.Printf("[webhook] unmarshal error: %v", err)
		msg.Ack()
		return
	}

	webhookURL := msg.Header.Get("X-Webhook-URL")
	if webhookURL == "" {
		log.Printf("[webhook] missing webhook URL for payment %s", payload.PaymentID)
		msg.Ack()
		return
	}

	if err := d.deliverWebhook(ctx, payload, webhookURL); err != nil {
		log.Printf("[webhook] delivery failed for %s: %v", payload.PaymentID, err)
		d.scheduleRetry(ctx, payload, webhookURL)
	} else {
		log.Printf("[webhook] delivered successfully to %s for payment %s", webhookURL, payload.PaymentID)
	}

	msg.Ack()
}

func (d *Dispatcher) deliverWebhook(ctx context.Context, payload models.WebhookPayload, webhookURL string) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	merchant, err := d.db.GetMerchantByID(ctx, payload.MerchantID)
	if err != nil || merchant == nil {
		return fmt.Errorf("merchant not found: %w", err)
	}

	signature := d.generateSignature(body, merchant.APIKey)

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("request creation error: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Cobri-Signature", signature)
	req.Header.Set("X-Cobri-Event", payload.Event)
	req.Header.Set("X-Cobri-Timestamp", payload.Timestamp)
	req.Header.Set("User-Agent", "Cobri-Webhook/1.0")

	start := time.Now()
	resp, err := d.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		return fmt.Errorf("http error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("non-2xx response: %d (latency: %s)", resp.StatusCode, latency)
	}

	d.logDelivery(ctx, payload, webhookURL, resp.StatusCode)
	return nil
}

func (d *Dispatcher) scheduleRetry(ctx context.Context, payload models.WebhookPayload, webhookURL string) {
	retryDelay := d.cfg.RetryInterval

	for attempt := 1; attempt <= d.cfg.MaxRetries; attempt++ {
		log.Printf("[webhook] retry %d/%d for payment %s in %s",
			attempt, d.cfg.MaxRetries, payload.PaymentID, retryDelay)

		select {
		case <-ctx.Done():
			return
		case <-time.After(retryDelay):
		}

		err := d.deliverWebhook(ctx, payload, webhookURL)
		if err == nil {
			return
		}

		log.Printf("[webhook] retry %d failed: %v", attempt, err)
		retryDelay *= 2
		if retryDelay > 5*time.Minute {
			retryDelay = 5 * time.Minute
		}
	}

	log.Printf("[webhook] all %d retries exhausted for payment %s", d.cfg.MaxRetries, payload.PaymentID)
}

func (d *Dispatcher) generateSignature(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func (d *Dispatcher) logDelivery(ctx context.Context, payload models.WebhookPayload, url string, statusCode int) {
	event := &models.WebhookEvent{
		ID:         uuid.New().String(),
		MerchantID: payload.MerchantID,
		PaymentID:  payload.PaymentID,
		EventType:  payload.Event,
		URL:        url,
		Status:     fmt.Sprintf("delivered_%d", statusCode),
		Attempts:   1,
		CreatedAt:  time.Now().UTC(),
	}

	data, _ := json.Marshal(payload)
	event.Payload = data

	go func() {
		_, err := d.db.Pool.Exec(ctx,
			`INSERT INTO webhook_events (id, merchant_id, payment_id, event_type, payload, url, status, attempts, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			event.ID, event.MerchantID, event.PaymentID, event.EventType,
			event.Payload, event.URL, event.Status, event.Attempts, event.CreatedAt,
		)
		if err != nil {
			log.Printf("[webhook] failed to log delivery: %v", err)
		}
	}()
}
