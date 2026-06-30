CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE merchant_tier AS ENUM ('free', 'starter', 'business', 'enterprise');
CREATE TYPE payment_status AS ENUM ('pending', 'paid', 'confirmed', 'expired', 'failed');
CREATE TYPE chain_type AS ENUM ('solana', 'polygon', 'bsc', 'ethereum', 'bitcoin', 'tron', 'base');
CREATE TYPE event_type AS ENUM ('payment.pending', 'payment.completed', 'payment.confirmed', 'payment.expired', 'payment.failed');

CREATE TABLE merchants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    api_key VARCHAR(255) UNIQUE NOT NULL,
    tier merchant_tier NOT NULL DEFAULT 'free',
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_merchants_email ON merchants(email);
CREATE INDEX idx_merchants_api_key ON merchants(api_key);

CREATE TABLE wallets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    address VARCHAR(255) NOT NULL,
    chain chain_type NOT NULL,
    currency VARCHAR(10) NOT NULL,
    label VARCHAR(255) DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(merchant_id, address, chain)
);

CREATE INDEX idx_wallets_merchant ON wallets(merchant_id);
CREATE INDEX idx_wallets_chain ON wallets(chain);
CREATE INDEX idx_wallets_address ON wallets(address);

CREATE TABLE payment_intents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    wallet_id UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    amount DECIMAL(20, 6) NOT NULL,
    currency VARCHAR(10) NOT NULL,
    chain chain_type NOT NULL,
    status payment_status NOT NULL DEFAULT 'pending',
    description TEXT DEFAULT '',
    webhook_url VARCHAR(1024) DEFAULT '',
    redirect_url VARCHAR(1024) DEFAULT '',
    customer_email VARCHAR(255) DEFAULT '',
    tx_hash VARCHAR(255) DEFAULT '',
    sender_address VARCHAR(255) DEFAULT '',
    confirmations INT NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_merchant ON payment_intents(merchant_id);
CREATE INDEX idx_payments_wallet ON payment_intents(wallet_id);
CREATE INDEX idx_payments_status ON payment_intents(status);
CREATE INDEX idx_payments_wallet_status ON payment_intents(wallet_id, status);

CREATE TABLE webhook_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    payment_id UUID NOT NULL REFERENCES payment_intents(id) ON DELETE CASCADE,
    event_type event_type NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}',
    url VARCHAR(1024) NOT NULL,
    status VARCHAR(50) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_merchant ON webhook_events(merchant_id);
CREATE INDEX idx_webhook_payment ON webhook_events(payment_id);

CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    payment_id UUID NOT NULL REFERENCES payment_intents(id) ON DELETE CASCADE,
    number VARCHAR(50) NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    client_id VARCHAR(255) DEFAULT '',
    items JSONB NOT NULL DEFAULT '[]',
    subtotal DECIMAL(20, 6) NOT NULL,
    tax DECIMAL(20, 6) NOT NULL DEFAULT 0,
    total DECIMAL(20, 6) NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'USDC',
    pdf_url VARCHAR(1024) DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(merchant_id, number)
);

CREATE INDEX idx_invoices_merchant ON invoices(merchant_id);
