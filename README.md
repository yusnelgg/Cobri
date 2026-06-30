# Cobri

> Full API documentation at **[docs/index.html](docs/index.html)** — open in browser.

Non-custodial crypto payment gateway for LATAM. Merchants receive stablecoin payments directly to their wallets. Cobri never touches the funds.

## Stack

| Layer | Technology |
|---|---|
| Language | Go 1.22+ |
| API | Chi v5 |
| Database | PostgreSQL 16 (pgx v5) |
| Cache | Redis |
| Messaging | NATS JetStream (webhooks) |
| Blockchain | Solana, Polygon, BSC, Ethereum, Base, Tron |
| Checkout UI | Vue 3 (SPA) |
| Infra | Docker Compose |

## Architecture

```
                    ┌──────────┐
                    │  Client  │
                    │ (Browser)│
                    └────┬─────┘
                         │
                    ┌────▼─────┐      ┌───────────┐
                    │  API     │◄────►│ PostgreSQL │
                    │ :8080    │      └───────────┘
                    └────┬─────┘
                         │
              ┌──────────┼──────────┐
              │          │          │
        ┌─────▼────┐ ┌──▼───┐ ┌───▼──────┐
        │  Redis   │ │NATS  │ │ Checkout │
        │ (cache)  │ │ Jet  │ │ (Vue SPA)│
        └──────────┘ └──┬───┘ └──────────┘
                        │
              ┌─────────┼─────────┐
              │                   │
        ┌─────▼──────┐     ┌─────▼──────┐
        │  Listener  │     │  Webhook   │
        │(blockchain)│     │ Dispatcher │
        └─────┬──────┘     └────────────┘
              │
        ┌─────▼──────┐
        │ Solana RPC │
        │ Polygon    │
        │ BSC, etc   │
        └────────────┘
```

Three independent binaries:
- **api** — HTTP server (CRUD merchants, wallets, payments)
- **listener** — Blockchain scanner, detects payments, publishes events
- **webhook** — Consumes NATS events, delivers HTTP POST to merchants

## Quick Start

```bash
# Requirements: Go 1.22+, PostgreSQL 16+, NATS with JetStream, Redis
cp .env.example .env

# Database
createdb cobri
psql -h localhost -U cobri -d cobri -f migrations/001_init.sql

# Start dependencies
nats-server -js
redis-server

# Run API
go run ./cmd/api
```

Or with Docker:

```bash
docker compose up -d postgres redis nats
make migrate-docker
make run-api
```

## Project Structure

```
cobri/
├── cmd/
│   ├── api/          # HTTP API entrypoint
│   ├── listener/     # Blockchain scanner entrypoint
│   └── webhook/      # Webhook dispatcher entrypoint
├── internal/
│   ├── api/          # HTTP handlers (auth, payments, wallets)
│   ├── auth/         # JWT + bcrypt
│   ├── blockchain/   # Listener + RPC clients (Solana)
│   ├── config/       # Environment config
│   ├── db/           # PostgreSQL repository (pgx)
│   ├── middleware/    # CORS, Auth, Logger
│   ├── models/       # Structs, enums
│   └── webhook/      # NATS → HTTP dispatcher
├── migrations/       # SQL (001_init.sql)
├── web/              # Checkout frontend (Vue 3)
├── pkg/              # Shared utilities
├── Dockerfile        # Multi-stage build
├── docker-compose.yml
└── Makefile
```

## Security Model

**Non-custodial**: Cobri never holds or signs transactions. Merchants register their own public wallet addresses; Cobri only reads the blockchain to detect incoming payments. No fund custody risk, no money transmitter license required.

**API**:
- Authentication via JWT (HS256, 15min expiry) + API Key
- Passwords hashed with bcrypt
- Configurable CORS
- Webhooks signed with HMAC-SHA256

## License

MIT — see [LICENSE](LICENSE).
