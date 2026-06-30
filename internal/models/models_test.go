package models

import (
	"testing"
)

func TestTierLimitsFree(t *testing.T) {
	limits, ok := TierLimitsMap[TierFree]
	if !ok {
		t.Fatal("TierFree should have limits defined")
	}
	if limits.MaxTransactions != 5 {
		t.Errorf("expected MaxTransactions=5, got %d", limits.MaxTransactions)
	}
	if limits.MaxWallets != 1 {
		t.Errorf("expected MaxWallets=1, got %d", limits.MaxWallets)
	}
	if limits.Webhooks {
		t.Error("Free tier should not have webhooks")
	}
	if limits.Invoices {
		t.Error("Free tier should not have invoices")
	}
	if limits.MultiChain {
		t.Error("Free tier should not have multi-chain")
	}
}

func TestTierLimitsStarter(t *testing.T) {
	limits, ok := TierLimitsMap[TierStarter]
	if !ok {
		t.Fatal("TierStarter should have limits defined")
	}
	if limits.MaxTransactions != 500 {
		t.Errorf("expected MaxTransactions=500, got %d", limits.MaxTransactions)
	}
	if limits.MaxWallets != 3 {
		t.Errorf("expected MaxWallets=3, got %d", limits.MaxWallets)
	}
	if !limits.Webhooks {
		t.Error("Starter tier should have webhooks")
	}
	if !limits.Invoices {
		t.Error("Starter tier should have invoices")
	}
	if limits.MultiChain {
		t.Error("Starter tier should not have multi-chain")
	}
}

func TestTierLimitsBusiness(t *testing.T) {
	limits, ok := TierLimitsMap[TierBusiness]
	if !ok {
		t.Fatal("TierBusiness should have limits defined")
	}
	if limits.MaxTransactions != 5000 {
		t.Errorf("expected MaxTransactions=5000, got %d", limits.MaxTransactions)
	}
	if limits.MaxWallets != 10 {
		t.Errorf("expected MaxWallets=10, got %d", limits.MaxWallets)
	}
	if !limits.Webhooks {
		t.Error("Business tier should have webhooks")
	}
	if !limits.Invoices {
		t.Error("Business tier should have invoices")
	}
	if !limits.MultiChain {
		t.Error("Business tier should have multi-chain")
	}
}

func TestTierLimitsEnterprise(t *testing.T) {
	limits, ok := TierLimitsMap[TierEnterprise]
	if !ok {
		t.Fatal("TierEnterprise should have limits defined")
	}
	if limits.MaxTransactions != -1 {
		t.Errorf("expected MaxTransactions=-1 (unlimited), got %d", limits.MaxTransactions)
	}
	if limits.MaxWallets != 100 {
		t.Errorf("expected MaxWallets=100, got %d", limits.MaxWallets)
	}
	if !limits.Webhooks {
		t.Error("Enterprise tier should have webhooks")
	}
	if !limits.Invoices {
		t.Error("Enterprise tier should have invoices")
	}
	if !limits.MultiChain {
		t.Error("Enterprise tier should have multi-chain")
	}
}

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
