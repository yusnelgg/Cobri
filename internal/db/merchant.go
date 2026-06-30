package db

import (
	"context"
	"time"

	"github.com/cobri/cobri/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (db *DB) CreateMerchant(ctx context.Context, email, name, passwordHash string) (*models.Merchant, error) {
	m := &models.Merchant{
		ID:        uuid.New().String(),
		Email:     email,
		Name:      name,
		Password:  passwordHash,
		APIKey:    uuid.New().String(),
		Tier:      string(models.TierFree),
		Active:    true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err := db.Pool.Exec(ctx,
		`INSERT INTO merchants (id, email, name, password_hash, api_key, tier, active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		m.ID, m.Email, m.Name, m.Password, m.APIKey, m.Tier, m.Active, m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (db *DB) GetMerchantByEmail(ctx context.Context, email string) (*models.Merchant, error) {
	m := &models.Merchant{}
	err := db.Pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash, api_key, tier, active, created_at, updated_at
		 FROM merchants WHERE email = $1`, email,
	).Scan(&m.ID, &m.Email, &m.Name, &m.Password, &m.APIKey, &m.Tier, &m.Active, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return m, nil
}

func (db *DB) GetMerchantByID(ctx context.Context, id string) (*models.Merchant, error) {
	m := &models.Merchant{}
	err := db.Pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash, api_key, tier, active, created_at, updated_at
		 FROM merchants WHERE id = $1`, id,
	).Scan(&m.ID, &m.Email, &m.Name, &m.Password, &m.APIKey, &m.Tier, &m.Active, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return m, nil
}

func (db *DB) GetMerchantByAPIKey(ctx context.Context, apiKey string) (*models.Merchant, error) {
	m := &models.Merchant{}
	err := db.Pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash, api_key, tier, active, created_at, updated_at
		 FROM merchants WHERE api_key = $1 AND active = true`, apiKey,
	).Scan(&m.ID, &m.Email, &m.Name, &m.Password, &m.APIKey, &m.Tier, &m.Active, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return m, nil
}

func (db *DB) UpdateMerchantTier(ctx context.Context, id string, tier string) error {
	_, err := db.Pool.Exec(ctx,
		`UPDATE merchants SET tier = $1, updated_at = $2 WHERE id = $3`,
		tier, time.Now().UTC(), id,
	)
	return err
}

func (db *DB) GetMerchantTxCount(ctx context.Context, id string, since time.Time) (int, error) {
	var count int
	err := db.Pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM payment_intents WHERE merchant_id = $1 AND created_at >= $2`,
		id, since,
	).Scan(&count)
	return count, err
}
