package db

import (
	"context"
	"time"

	"github.com/cobri/cobri/internal/models"
	"github.com/google/uuid"
)

func (db *DB) CreatePayment(ctx context.Context, p *models.PaymentIntent) (*models.PaymentIntent, error) {
	p.ID = uuid.New().String()
	p.Status = string(models.StatusPending)
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = time.Now().UTC()

	_, err := db.Pool.Exec(ctx,
		`INSERT INTO payment_intents
		 (id, merchant_id, wallet_id, amount, currency, chain, status, description,
		  webhook_url, redirect_url, customer_email, expires_at, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		p.ID, p.MerchantID, p.WalletID, p.Amount, p.Currency, p.Chain, p.Status,
		p.Description, p.WebhookURL, p.RedirectURL, p.CustomerEmail,
		p.ExpiresAt, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (db *DB) GetPaymentByID(ctx context.Context, id string) (*models.PaymentIntent, error) {
	p := &models.PaymentIntent{}
	err := db.Pool.QueryRow(ctx,
		`SELECT id, merchant_id, wallet_id, amount, currency, chain, status,
		        description, webhook_url, redirect_url, customer_email,
		        COALESCE(tx_hash,''), COALESCE(sender_address,''), confirmations,
		        expires_at, paid_at, created_at, updated_at
		 FROM payment_intents WHERE id = $1`, id,
	).Scan(&p.ID, &p.MerchantID, &p.WalletID, &p.Amount, &p.Currency, &p.Chain,
		&p.Status, &p.Description, &p.WebhookURL, &p.RedirectURL, &p.CustomerEmail,
		&p.TXHash, &p.SenderAddress, &p.Confirmations,
		&p.ExpiresAt, &p.PaidAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (db *DB) GetPaymentsByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]models.PaymentIntent, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT id, merchant_id, wallet_id, amount, currency, chain, status,
		        description, webhook_url, redirect_url, customer_email,
		        COALESCE(tx_hash,''), COALESCE(sender_address,''), confirmations,
		        expires_at, paid_at, created_at, updated_at
		 FROM payment_intents
		 WHERE merchant_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		merchantID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.PaymentIntent
	for rows.Next() {
		var p models.PaymentIntent
		if err := rows.Scan(&p.ID, &p.MerchantID, &p.WalletID, &p.Amount, &p.Currency,
			&p.Chain, &p.Status, &p.Description, &p.WebhookURL, &p.RedirectURL,
			&p.CustomerEmail, &p.TXHash, &p.SenderAddress, &p.Confirmations,
			&p.ExpiresAt, &p.PaidAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, nil
}

func (db *DB) GetPendingPaymentsByWallet(ctx context.Context, walletID string) ([]models.PaymentIntent, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT id, merchant_id, wallet_id, amount, currency, chain, status,
		        description, webhook_url, redirect_url, customer_email,
		        COALESCE(tx_hash,''), COALESCE(sender_address,''), confirmations,
		        expires_at, paid_at, created_at, updated_at
		 FROM payment_intents
		 WHERE wallet_id = $1 AND status = 'pending' AND expires_at > NOW()`,
		walletID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.PaymentIntent
	for rows.Next() {
		var p models.PaymentIntent
		if err := rows.Scan(&p.ID, &p.MerchantID, &p.WalletID, &p.Amount, &p.Currency,
			&p.Chain, &p.Status, &p.Description, &p.WebhookURL, &p.RedirectURL,
			&p.CustomerEmail, &p.TXHash, &p.SenderAddress, &p.Confirmations,
			&p.ExpiresAt, &p.PaidAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, nil
}

func (db *DB) UpdatePaymentStatus(ctx context.Context, id, status, txHash, senderAddress string, confirmations int) error {
	now := time.Now().UTC()
	_, err := db.Pool.Exec(ctx,
		`UPDATE payment_intents
		 SET status = $1, tx_hash = $2, sender_address = $3, confirmations = $4,
		     paid_at = CASE WHEN $1 IN ('paid','confirmed') THEN $5 ELSE paid_at END,
		     updated_at = $5
		 WHERE id = $6`,
		status, txHash, senderAddress, confirmations, now, id,
	)
	return err
}

func (db *DB) HasPendingPaymentForWallet(ctx context.Context, walletID, senderAddress string, amount float64) (bool, error) {
	var exists bool
	err := db.Pool.QueryRow(ctx,
		`SELECT EXISTS(
			SELECT 1 FROM payment_intents
			WHERE wallet_id = $1 AND sender_address = $2
			  AND amount = $3 AND status = 'paid'
		)`, walletID, senderAddress, amount,
	).Scan(&exists)
	return exists, err
}

type ExpiredPayment struct {
	ID         string
	MerchantID string
	Amount     float64
	Currency   string
	Chain      string
	WebhookURL string
}

func (db *DB) ExpirePendingPayments(ctx context.Context) ([]ExpiredPayment, error) {
	rows, err := db.Pool.Query(ctx,
		`UPDATE payment_intents
		 SET status = 'expired', updated_at = NOW()
		 WHERE status = 'pending' AND expires_at < NOW()
		 RETURNING id, merchant_id, amount, currency, chain, COALESCE(webhook_url, '')`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expired []ExpiredPayment
	for rows.Next() {
		var p ExpiredPayment
		if err := rows.Scan(&p.ID, &p.MerchantID, &p.Amount, &p.Currency, &p.Chain, &p.WebhookURL); err != nil {
			return nil, err
		}
		expired = append(expired, p)
	}
	return expired, nil
}
