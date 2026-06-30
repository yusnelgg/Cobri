package models

import (
	"testing"
)

func TestChainConstants(t *testing.T) {
	chains := []Chain{ChainSolana, ChainPolygon, ChainBSC, ChainEthereum, ChainBitcoin, ChainTron, ChainBase}
	expected := []string{"solana", "polygon", "bsc", "ethereum", "bitcoin", "tron", "base"}
	for i, c := range chains {
		if string(c) != expected[i] {
			t.Errorf("chain %d: expected '%s', got '%s'", i, expected[i], c)
		}
	}
}

func TestCurrencyConstants(t *testing.T) {
	if string(CurrencyUSDC) != "USDC" {
		t.Errorf("expected USDC, got %s", CurrencyUSDC)
	}
	if string(CurrencyUSDT) != "USDT" {
		t.Errorf("expected USDT, got %s", CurrencyUSDT)
	}
	if string(CurrencyETH) != "ETH" {
		t.Errorf("expected ETH, got %s", CurrencyETH)
	}
	if string(CurrencyBTC) != "BTC" {
		t.Errorf("expected BTC, got %s", CurrencyBTC)
	}
}

func TestPaymentStatusConstants(t *testing.T) {
	if string(StatusPending) != "pending" {
		t.Errorf("expected pending, got %s", StatusPending)
	}
	if string(StatusPaid) != "paid" {
		t.Errorf("expected paid, got %s", StatusPaid)
	}
	if string(StatusConfirmed) != "confirmed" {
		t.Errorf("expected confirmed, got %s", StatusConfirmed)
	}
	if string(StatusExpired) != "expired" {
		t.Errorf("expected expired, got %s", StatusExpired)
	}
	if string(StatusFailed) != "failed" {
		t.Errorf("expected failed, got %s", StatusFailed)
	}
}

func TestEventTypeConstants(t *testing.T) {
	if string(EventPaymentPending) != "payment.pending" {
		t.Errorf("expected payment.pending, got %s", EventPaymentPending)
	}
	if string(EventPaymentCompleted) != "payment.completed" {
		t.Errorf("expected payment.completed, got %s", EventPaymentCompleted)
	}
	if string(EventPaymentConfirmed) != "payment.confirmed" {
		t.Errorf("expected payment.confirmed, got %s", EventPaymentConfirmed)
	}
	if string(EventPaymentExpired) != "payment.expired" {
		t.Errorf("expected payment.expired, got %s", EventPaymentExpired)
	}
	if string(EventPaymentFailed) != "payment.failed" {
		t.Errorf("expected payment.failed, got %s", EventPaymentFailed)
	}
}
