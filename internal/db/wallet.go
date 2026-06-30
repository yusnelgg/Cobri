package db

import (
	"context"
	"time"

	"github.com/cobri/cobri/internal/models"
	"github.com/google/uuid"
)

func (db *DB) CreateWallet(ctx context.Context, merchantID, address, chain, currency, label string) (*models.Wallet, error) {
	w := &models.Wallet{
		ID:         uuid.New().String(),
		MerchantID: merchantID,
		Address:    address,
		Chain:      chain,
		Currency:   currency,
		Label:      label,
		Active:     true,
		CreatedAt:  time.Now().UTC(),
	}

	_, err := db.Pool.Exec(ctx,
		`INSERT INTO wallets (id, merchant_id, address, chain, currency, label, active, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		w.ID, w.MerchantID, w.Address, w.Chain, w.Currency, w.Label, w.Active, w.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (db *DB) GetWalletsByMerchant(ctx context.Context, merchantID string) ([]models.Wallet, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT id, merchant_id, address, chain, currency, label, active, created_at
		 FROM wallets WHERE merchant_id = $1 AND active = true ORDER BY created_at DESC`,
		merchantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wallets []models.Wallet
	for rows.Next() {
		var w models.Wallet
		if err := rows.Scan(&w.ID, &w.MerchantID, &w.Address, &w.Chain, &w.Currency, &w.Label, &w.Active, &w.CreatedAt); err != nil {
			return nil, err
		}
		wallets = append(wallets, w)
	}
	return wallets, nil
}

func (db *DB) GetWalletByID(ctx context.Context, id string) (*models.Wallet, error) {
	w := &models.Wallet{}
	err := db.Pool.QueryRow(ctx,
		`SELECT id, merchant_id, address, chain, currency, label, active, created_at
		 FROM wallets WHERE id = $1 AND active = true`, id,
	).Scan(&w.ID, &w.MerchantID, &w.Address, &w.Chain, &w.Currency, &w.Label, &w.Active, &w.CreatedAt)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (db *DB) GetMerchantWalletsForChain(ctx context.Context, chain string) ([]models.Wallet, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT w.id, w.merchant_id, w.address, w.chain, w.currency, w.label, w.active, w.created_at
		 FROM wallets w
		 JOIN merchants m ON m.id = w.merchant_id
		 WHERE w.chain = $1 AND w.active = true AND m.active = true`,
		chain,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wallets []models.Wallet
	for rows.Next() {
		var w models.Wallet
		if err := rows.Scan(&w.ID, &w.MerchantID, &w.Address, &w.Chain, &w.Currency, &w.Label, &w.Active, &w.CreatedAt); err != nil {
			return nil, err
		}
		wallets = append(wallets, w)
	}
	return wallets, nil
}

func (db *DB) GetWalletCount(ctx context.Context, merchantID string) (int, error) {
	var count int
	err := db.Pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM wallets WHERE merchant_id = $1 AND active = true`,
		merchantID,
	).Scan(&count)
	return count, err
}
