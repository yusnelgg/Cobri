# Cobri

> Full API documentation at **[docs/index.html](docs/index.html)** — open in browser.

Pasarela de pagos crypto **non-custodial** para LATAM. Los merchants reciben pagos en stablecoins directamente a sus wallets. Cobri nunca toca los fondos.

## Stack

| Capa | Tecnología |
|---|---|
| Lenguaje | Go 1.22+ |
| API | Chi v5 (router ligero) |
| Base de datos | PostgreSQL 16 (pgx v5) |
| Cache | Redis |
| Mensajería | NATS JetStream (webhooks) |
| Blockchain | Solana, Polygon, BSC, Ethereum, Base, Tron |
| Frontend checkout | Vue 3 (SPA) |
| Infra | Docker Compose |

## Arquitectura

```
                    ┌──────────┐
                    │  Cliente  │
                    │ (Browser) │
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

Tres binarios independientes:
- **api** — Servidor HTTP (CRUD merchants, wallets, payments)
- **listener** — Escanea blockchain, detecta pagos, publica eventos
- **webhook** — Consume eventos NATS, hace HTTP POST al merchant

## Quick Start

```bash
# 1. Clonar
git clone <repo> && cd cobri

# 2. Copiar env y editar si hace falta
cp .env.example .env

# 3. Iniciar infraestructura
docker compose up -d postgres redis nats

# 4. Migrar DB
make migrate-docker

# 5. Iniciar servicios
make run-api      # API :8080
make run-listener # Blockchain scanner
make run-webhook  # Webhook dispatcher
```

### Sin Docker

```bash
# PostgreSQL 16 corriendo en localhost:5432
createdb cobri
psql -h localhost -U cobri -d cobri -f migrations/001_init.sql

# NATS con JetStream
nats-server -js

# Redis
redis-server

# API
go run ./cmd/api
```

## Estructura del Proyecto

```
cobri/
├── cmd/
│   ├── api/          # Entrypoint API HTTP
│   ├── listener/     # Entrypoint blockchain scanner
│   └── webhook/      # Entrypoint webhook dispatcher
├── internal/
│   ├── api/          # Handlers HTTP (auth, payments, wallets)
│   ├── auth/         # JWT + bcrypt
│   ├── blockchain/   # Listener + clientes RPC (Solana)
│   ├── config/       # Config por entorno
│   ├── db/           # Repositorio PostgreSQL (pgx)
│   ├── middleware/    # CORS, Auth, Logger
│   ├── models/       # Structs, enums, tier limits
│   └── webhook/      # Dispatcher NATS → HTTP
├── migrations/       # SQL (001_init.sql)
├── web/              # Frontend checkout (Vue 3)
├── pkg/              # Utilidades compartidas
├── Dockerfile        # Multi-stage build
├── docker-compose.yml
└── Makefile
```

## Modelo de Seguridad

**Non-custodial**: Cobri nunca posee ni firma transacciones. Los merchants registran sus wallets públicas; Cobri solo lee la blockchain para detectar pagos entrantes. No hay riesgo de fuga de fondos ni licencia de money transmitter.

**API**:
- Autenticación via JWT (HS256, 15min exp) + API Key
- Passwords hasheados con bcrypt
- CORS configurable
- Webhooks firmados con HMAC-SHA256

## Planes y Límites

| Feature | Free | Starter ($49) | Business ($99) | Enterprise ($249) |
|---|---|---|---|---|
| Tx/mes | 5 | 500 | 5,000 | Ilimitadas |
| Wallets | 1 | 3 | 10 | 100 |
| Webhooks | ✗ | ✓ | ✓ | ✓ |
| Facturas | ✗ | ✓ | ✓ | ✓ |
| Multi-chain | ✗ | ✗ | ✓ | ✓ |

## Licencia

Privado — Uso interno.
