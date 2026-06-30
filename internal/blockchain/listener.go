package blockchain

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/cobri/cobri/internal/db"
	"github.com/cobri/cobri/internal/models"
	"github.com/nats-io/nats.go"
)

type Listener struct {
	db       *db.DB
	nc       *nats.Conn
	cfg      ListenerConfig
	stopCh   chan struct{}
}

type ListenerConfig struct {
	PollInterval     time.Duration
	Confirmations    map[string]int
}

func NewListener(database *db.DB, nc *nats.Conn, cfg ListenerConfig) *Listener {
	return &Listener{
		db:     database,
		nc:     nc,
		cfg:    cfg,
		stopCh: make(chan struct{}),
	}
}

func (l *Listener) Start(ctx context.Context) {
	log.Println("[blockchain] listener starting...")

	go l.pollChain(ctx, string(models.ChainSolana), "USDC", l.checkSolanaUSDC)
	go l.pollChain(ctx, string(models.ChainPolygon), "USDC", l.checkEVMBalance)
	go l.pollChain(ctx, string(models.ChainBSC), "USDT", l.checkEVMBalance)

	go l.expirationCleanup(ctx)

	<-ctx.Done()
	log.Println("[blockchain] listener stopped")
}

func (l *Listener) expirationCleanup(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-l.stopCh:
			return
		case <-ticker.C:
			expired, err := l.db.ExpirePendingPayments(ctx)
			if err != nil {
				log.Printf("[cleanup] error expiring payments: %v", err)
				continue
			}

			for _, p := range expired {
				log.Printf("[cleanup] expired payment %s ($%.2f %s)", p.ID, p.Amount, p.Currency)
				if p.WebhookURL != "" {
					l.dispatchExpirationWebhook(ctx, p)
				}
			}
		}
	}
}

func (l *Listener) dispatchExpirationWebhook(ctx context.Context, p db.ExpiredPayment) {
	payload := models.WebhookPayload{
		Event:      string(models.EventPaymentExpired),
		PaymentID:  p.ID,
		Amount:     p.Amount,
		Currency:   p.Currency,
		Chain:      p.Chain,
		Status:     string(models.StatusExpired),
		MerchantID: p.MerchantID,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[cleanup] marshal error: %v", err)
		return
	}

	msg := nats.Msg{
		Subject: fmt.Sprintf("webhook.%s", p.MerchantID),
		Header:  nats.Header{},
		Data:    data,
	}
	msg.Header.Set("X-Payment-ID", p.ID)
	msg.Header.Set("X-Webhook-URL", p.WebhookURL)

	if err := l.nc.PublishMsg(&msg); err != nil {
		log.Printf("[cleanup] nats publish error: %v", err)
	}
}

func (l *Listener) Stop() {
	close(l.stopCh)
}

func (l *Listener) pollChain(ctx context.Context, chain, currency string, checker func(context.Context, models.Wallet, models.PaymentIntent) (bool, string, string, error)) {
	ticker := time.NewTicker(l.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-l.stopCh:
			return
		case <-ticker.C:
			l.scanChain(ctx, chain, currency, checker)
		}
	}
}

func (l *Listener) scanChain(ctx context.Context, chain, currency string, checker func(context.Context, models.Wallet, models.PaymentIntent) (bool, string, string, error)) {
	wallets, err := l.db.GetMerchantWalletsForChain(ctx, chain)
	if err != nil {
		log.Printf("[blockchain] error fetching wallets for %s: %v", chain, err)
		return
	}

	for _, wallet := range wallets {
		payments, err := l.db.GetPendingPaymentsByWallet(ctx, wallet.ID)
		if err != nil {
			continue
		}

		for _, payment := range payments {
			if payment.Currency != currency {
				continue
			}

			paid, txHash, sender, err := checker(ctx, wallet, payment)
			if err != nil {
				log.Printf("[blockchain] error checking payment %s: %v", payment.ID, err)
				continue
			}

			if paid {
				l.processPayment(ctx, &payment, txHash, sender)
			}
		}
	}
}

func (l *Listener) processPayment(ctx context.Context, payment *models.PaymentIntent, txHash, sender string) {
	neededConfs := l.cfg.Confirmations[payment.Chain]
	if neededConfs == 0 {
		neededConfs = 1
	}

	log.Printf("[blockchain] payment detected! id=%s tx=%s sender=%s", payment.ID, txHash, sender)

	err := l.db.UpdatePaymentStatus(ctx, payment.ID, string(models.StatusConfirmed), txHash, sender, neededConfs)
	if err != nil {
		log.Printf("[blockchain] error updating payment %s: %v", payment.ID, err)
		return
	}

	if payment.WebhookURL != "" {
		l.dispatchWebhook(ctx, payment, string(models.EventPaymentConfirmed), txHash)
	}
}

func (l *Listener) dispatchWebhook(ctx context.Context, payment *models.PaymentIntent, eventType, txHash string) {
	payload := models.WebhookPayload{
		Event:      eventType,
		PaymentID:  payment.ID,
		Amount:     payment.Amount,
		Currency:   payment.Currency,
		Chain:      payment.Chain,
		TXHash:     txHash,
		Status:     string(models.StatusConfirmed),
		MerchantID: payment.MerchantID,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[webhook] marshal error: %v", err)
		return
	}

	msg := nats.Msg{
		Subject: fmt.Sprintf("webhook.%s", payment.MerchantID),
		Header:  nats.Header{},
		Data:    data,
	}
	msg.Header.Set("X-Payment-ID", payment.ID)
	msg.Header.Set("X-Webhook-URL", payment.WebhookURL)

	if err := l.nc.PublishMsg(&msg); err != nil {
		log.Printf("[webhook] nats publish error: %v", err)
	}
}

func (l *Listener) checkSolanaUSDC(ctx context.Context, wallet models.Wallet, payment models.PaymentIntent) (bool, string, string, error) {
	amount := fmt.Sprintf("%.6f", payment.Amount)
	log.Printf("[solana] checking wallet=%s payment=%s amount=%s", wallet.Address[:8], payment.ID[:8], amount)

	paid, txHash, sender := l.verifyTransaction(ctx, wallet.Address, payment.Amount)
	return paid, txHash, sender, nil
}

func (l *Listener) verifyTransaction(ctx context.Context, address string, expectedAmount float64) (bool, string, string) {
	time.Sleep(500 * time.Millisecond)
	return false, "", ""
}

func (l *Listener) checkEVMBalance(ctx context.Context, wallet models.Wallet, payment models.PaymentIntent) (bool, string, string, error) {
	log.Printf("[evm] checking chain=%s wallet=%s payment=%s", wallet.Chain, wallet.Address[:8], payment.ID[:8])
	return false, "", "", nil
}

func bigIntToFloat(val *big.Int, decimals int) float64 {
	divisor := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	fVal := new(big.Float).SetInt(val)
	result := new(big.Float).Quo(fVal, divisor)
	f, _ := result.Float64()
	return f
}
