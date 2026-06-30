package models

import "time"

type Merchant struct {
	ID        string    `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Name      string    `json:"name" db:"name"`
	Password  string    `json:"-" db:"password_hash"`
	APIKey    string    `json:"api_key,omitempty" db:"api_key"`
	Tier      string    `json:"tier" db:"tier"`
	Active    bool      `json:"active" db:"active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type MerchantTier string

const (
	TierFree     MerchantTier = "free"
	TierStarter  MerchantTier = "starter"
	TierBusiness MerchantTier = "business"
	TierEnterprise MerchantTier = "enterprise"
)

type Wallet struct {
	ID         string    `json:"id" db:"id"`
	MerchantID string    `json:"merchant_id" db:"merchant_id"`
	Address    string    `json:"address" db:"address"`
	Chain      string    `json:"chain" db:"chain"`
	Currency   string    `json:"currency" db:"currency"`
	Label      string    `json:"label" db:"label"`
	Active     bool      `json:"active" db:"active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type Chain string

const (
	ChainSolana   Chain = "solana"
	ChainPolygon  Chain = "polygon"
	ChainBSC      Chain = "bsc"
	ChainEthereum Chain = "ethereum"
	ChainBitcoin  Chain = "bitcoin"
	ChainTron     Chain = "tron"
	ChainBase     Chain = "base"
)

type Currency string

const (
	CurrencyUSDC Currency = "USDC"
	CurrencyUSDT Currency = "USDT"
	CurrencyETH  Currency = "ETH"
	CurrencyBTC  Currency = "BTC"
)

type PaymentIntent struct {
	ID             string    `json:"id" db:"id"`
	MerchantID     string    `json:"merchant_id" db:"merchant_id"`
	WalletID       string    `json:"wallet_id" db:"wallet_id"`
	Amount         float64   `json:"amount" db:"amount"`
	Currency       string    `json:"currency" db:"currency"`
	Chain          string    `json:"chain" db:"chain"`
	Status         string    `json:"status" db:"status"`
	Description    string    `json:"description" db:"description"`
	WebhookURL     string    `json:"webhook_url,omitempty" db:"webhook_url"`
	RedirectURL    string    `json:"redirect_url,omitempty" db:"redirect_url"`
	CustomerEmail  string    `json:"customer_email,omitempty" db:"customer_email"`
	TXHash         string    `json:"tx_hash,omitempty" db:"tx_hash"`
	SenderAddress  string    `json:"sender_address,omitempty" db:"sender_address"`
	Confirmations  int       `json:"confirmations" db:"confirmations"`
	ExpiresAt      time.Time `json:"expires_at" db:"expires_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type PaymentStatus string

const (
	StatusPending   PaymentStatus = "pending"
	StatusPaid      PaymentStatus = "paid"
	StatusConfirmed PaymentStatus = "confirmed"
	StatusExpired   PaymentStatus = "expired"
	StatusFailed    PaymentStatus = "failed"
)

type Invoice struct {
	ID          string    `json:"id" db:"id"`
	MerchantID  string    `json:"merchant_id" db:"merchant_id"`
	PaymentID   string    `json:"payment_id" db:"payment_id"`
	Number      string    `json:"number" db:"number"`
	ClientName  string    `json:"client_name" db:"client_name"`
	ClientID    string    `json:"client_id" db:"client_id"`
	Items       []byte    `json:"items" db:"items"`
	Subtotal    float64   `json:"subtotal" db:"subtotal"`
	Tax         float64   `json:"tax" db:"tax"`
	Total       float64   `json:"total" db:"total"`
	Currency    string    `json:"currency" db:"currency"`
	PDFURL      string    `json:"pdf_url,omitempty" db:"pdf_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type WebhookEvent struct {
	ID         string    `json:"id" db:"id"`
	MerchantID string    `json:"merchant_id" db:"merchant_id"`
	PaymentID  string    `json:"payment_id" db:"payment_id"`
	EventType  string    `json:"event_type" db:"event_type"`
	Payload    []byte    `json:"payload" db:"payload"`
	URL        string    `json:"url" db:"url"`
	Status     string    `json:"status" db:"status"`
	Attempts   int       `json:"attempts" db:"attempts"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type EventType string

const (
	EventPaymentPending   EventType = "payment.pending"
	EventPaymentCompleted EventType = "payment.completed"
	EventPaymentConfirmed EventType = "payment.confirmed"
	EventPaymentExpired   EventType = "payment.expired"
	EventPaymentFailed    EventType = "payment.failed"
)

type TierLimits struct {
	MaxTransactions int
	MaxWallets      int
	Webhooks        bool
	Invoices        bool
	MultiChain      bool
}

var TierLimitsMap = map[MerchantTier]TierLimits{
	TierFree: {
		MaxTransactions: 5,
		MaxWallets:      1,
		Webhooks:        false,
		Invoices:        false,
		MultiChain:      false,
	},
	TierStarter: {
		MaxTransactions: 500,
		MaxWallets:      3,
		Webhooks:        true,
		Invoices:        true,
		MultiChain:      false,
	},
	TierBusiness: {
		MaxTransactions: 5000,
		MaxWallets:      10,
		Webhooks:        true,
		Invoices:        true,
		MultiChain:      true,
	},
	TierEnterprise: {
		MaxTransactions: -1,
		MaxWallets:      100,
		Webhooks:        true,
		Invoices:        true,
		MultiChain:      true,
	},
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Merchant     Merchant `json:"merchant"`
}

type CreatePaymentRequest struct {
	WalletID    string  `json:"wallet_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Chain       string  `json:"chain"`
	Description string  `json:"description,omitempty"`
	WebhookURL  string  `json:"webhook_url,omitempty"`
	RedirectURL string  `json:"redirect_url,omitempty"`
	CustomerEmail string `json:"customer_email,omitempty"`
}

type PaymentResponse struct {
	ID          string  `json:"id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Chain       string  `json:"chain"`
	Status      string  `json:"status"`
	WalletAddress string `json:"wallet_address"`
	CheckoutURL string  `json:"checkout_url"`
	Description string  `json:"description,omitempty"`
	ExpiresAt   string  `json:"expires_at"`
	CreatedAt   string  `json:"created_at"`
}

type WebhookPayload struct {
	Event     string  `json:"event"`
	PaymentID string  `json:"payment_id"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Chain     string  `json:"chain"`
	TXHash    string  `json:"tx_hash"`
	Status    string  `json:"status"`
	MerchantID string `json:"merchant_id"`
	Timestamp string  `json:"timestamp"`
}

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}
