# Bullish API Wrapper

A REST wrapper/proxy for the Bullish Trading API that exposes a simplified, consistent interface for orders, balances, instruments, positions, and trades. It includes best-effort local handling for leverage, margin mode, and position mode when Bullish does not expose those controls in REST.

## Requirements

- Go 1.22+
- Bullish API credentials (HMAC or ECDSA)
- Network access to Bullish API (VPS recommended if region is restricted)

## Quick Start

1) Copy the example environment file and fill in your credentials:

```
cp .env.example .env
```

2) Run tests:

```
go test ./...
```

3) Start the server:

```
go run ./cmd/bullish-api
```

By default the server listens on `:8080` and serves under `/api/v1/bullish`.

## Endpoints (Wrapper)

- `GET /health`
- `GET /orders`
- `POST /orders`
- `DELETE /orders`
- `DELETE /orders/all`
- `GET /orders/{orderId}`
- `GET /positions`
- `GET /instruments`
- `GET /balance`
- `GET /trades`
- `GET|POST /leverage` (best-effort, local state)
- `GET|POST /margin-mode` (best-effort, local state)
- `GET|POST /position-mode` (best-effort, local state)

## Local-Only Behavior (Best-Effort)

Bullish REST does not expose leverage, margin-mode, or position-mode controls. This wrapper implements these endpoints locally:

- Values are stored in memory per symbol.
- Defaults: `marginMode=CROSS`, `positionMode=ONEWAY`.
- Leverage uses Bullish max leverage as a ceiling when available.
- Local state resets on server restart.

If you need persistence (file/Redis), add a storage layer.

## Testing on VPS (recommended)

```
go test ./...
go run ./cmd/bullish-api
```

Example order:

```
curl -X POST "http://localhost:8080/api/v1/bullish/orders" \
  -H "Content-Type: application/json" \
  -d '{"symbol":"BTCUSD","side":"BUY","type":"LIMIT","quantity":"0.001","price":"30000.00","timeInForce":"GTC"}'
```

## OpenAPI

The wrapper contract is documented in `openapi.yaml`.
# Bullish Exchange API Wrapper

A Go REST API proxy for the [Bullish cryptocurrency exchange](https://exchange.bullish.com/).
Translates simplified REST endpoints into the Bullish Trading API v2 protocol (authentication, signing, nonce management).

## Quick Start

```bash
# 1. Clone and build
git clone <your-repo-url>
cd bullish-api
go build -o bullish-api ./cmd/bullish-api

# 2. Configure
cp .env.example .env
# Edit .env with your Bullish credentials

# 3. Run
./bullish-api
```

The server starts on `:8080` by default. All endpoints are under `/api/v1/bullish/`.

## VPS Deployment

```bash
# On your VPS (where Bullish is accessible)
git clone <your-repo-url>
cd bullish-api

# Build (requires Go 1.22+)
go build -o bullish-api ./cmd/bullish-api

# Or cross-compile from your machine for Linux VPS:
# GOOS=linux GOARCH=amd64 go build -o bullish-api ./cmd/bullish-api

# Configure credentials
cp .env.example .env
nano .env   # Set your HMAC keys

# Run in background
nohup ./bullish-api > bullish-api.log 2>&1 &

# Or with systemd (recommended)
# See systemd section below
```

### Systemd Service (recommended for VPS)

Create `/etc/systemd/system/bullish-api.service`:

```ini
[Unit]
Description=Bullish API Wrapper
After=network.target

[Service]
Type=simple
User=deploy
WorkingDirectory=/home/deploy/bullish-api
ExecStart=/home/deploy/bullish-api/bullish-api
Restart=always
RestartSec=5
EnvironmentFile=/home/deploy/bullish-api/.env

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable bullish-api
sudo systemctl start bullish-api
sudo journalctl -u bullish-api -f   # tail logs
```

## Configuration (.env)

| Variable | Required | Default | Description |
|---|---|---|---|
| `SERVER_ADDR` | No | `:8080` | Listen address |
| `SERVER_BASE_PATH` | No | `/api/v1/bullish` | Base path for all endpoints |
| `BULLISH_BASE_URL` | No | `https://api.exchange.bullish.com/trading-api` | Bullish API base URL |
| `BULLISH_KEY_TYPE` | Yes | - | `HMAC` or `ECDSA` |
| `BULLISH_PUBLIC_KEY` | Yes | - | Your API public key |
| `BULLISH_SECRET` | Yes (HMAC) | - | Your HMAC secret |
| `BULLISH_PRIVATE_KEY_PEM` | Yes (ECDSA) | - | PEM-encoded private key |
| `BULLISH_USER_ID` | Yes (ECDSA) | - | User ID from metadata |
| `BULLISH_TRADING_ACCOUNT_ID` | No | auto-detect | Trading account ID |
| `BULLISH_RATE_LIMIT_TOKEN` | No | - | Rate limit token |
| `BULLISH_ALLOW_MARGIN` | No | `false` | Default allowBorrow on orders |
| `BULLISH_NONCE_WINDOW_ENABLED` | No | `false` | Enable out-of-order nonces |
| `BULLISH_TIMEOUT` | No | `15s` | HTTP client timeout |

For the **sandbox** environment, set:
```
BULLISH_BASE_URL=https://api.simnext.bullish-test.com/trading-api
```

## Testing with curl

### Health Check (no auth needed)

```bash
curl http://localhost:8080/health
```

### Public Endpoints (no Bullish keys needed)

```bash
# Get all instruments/markets
curl http://localhost:8080/api/v1/bullish/instruments

# Get specific market
curl "http://localhost:8080/api/v1/bullish/instruments?symbol=BTCUSDC"
```

### Private Endpoints (need valid keys in .env)

```bash
# Get account balance
curl http://localhost:8080/api/v1/bullish/balance

# List open orders
curl http://localhost:8080/api/v1/bullish/orders

# List orders filtered by symbol
curl "http://localhost:8080/api/v1/bullish/orders?symbol=BTCUSDC&status=OPEN"

# Get order by ID
curl http://localhost:8080/api/v1/bullish/orders/390755652232282113

# Create a limit order
curl -X POST http://localhost:8080/api/v1/bullish/orders \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "BTCUSDC",
    "side": "BUY",
    "type": "LIMIT",
    "quantity": "0.001",
    "price": "10000.00",
    "timeInForce": "GTC"
  }'

# Create a market order
curl -X POST http://localhost:8080/api/v1/bullish/orders \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "BTCUSDC",
    "side": "BUY",
    "type": "MARKET",
    "quantity": "0.001"
  }'

# Cancel an order
curl -X DELETE http://localhost:8080/api/v1/bullish/orders \
  -H "Content-Type: application/json" \
  -d '{"symbol": "BTCUSDC", "orderId": "390755652232282113"}'

# Cancel all orders
curl -X DELETE http://localhost:8080/api/v1/bullish/orders/all

# Cancel all orders for a symbol
curl -X DELETE "http://localhost:8080/api/v1/bullish/orders/all?symbol=BTCUSDC"

# Get positions (derivatives only)
curl http://localhost:8080/api/v1/bullish/positions

# Get trade/fill history
curl http://localhost:8080/api/v1/bullish/trades
curl "http://localhost:8080/api/v1/bullish/trades?symbol=BTCUSDC"
```

## Endpoints Reference

| Method | Path | Description | Auth |
|---|---|---|---|
| GET | `/health` | Health check | No |
| GET | `/api/v1/bullish/instruments` | Market/asset configuration | No |
| GET | `/api/v1/bullish/balance` | Account balances | Yes |
| GET | `/api/v1/bullish/orders` | List orders (24h, filterable) | Yes |
| GET | `/api/v1/bullish/orders/{id}` | Get order by ID | Yes |
| POST | `/api/v1/bullish/orders` | Create order | Yes |
| DELETE | `/api/v1/bullish/orders` | Cancel order | Yes |
| DELETE | `/api/v1/bullish/orders/all` | Cancel all orders | Yes |
| GET | `/api/v1/bullish/positions` | Derivatives positions | Yes |
| GET | `/api/v1/bullish/trades` | Trade/fill history | Yes |
| GET | `/api/v1/bullish/leverage` | 501 - not available | - |
| POST | `/api/v1/bullish/leverage` | 501 - not available | - |
| GET | `/api/v1/bullish/margin-mode` | 501 - not available | - |
| POST | `/api/v1/bullish/margin-mode` | 501 - not available | - |
| GET | `/api/v1/bullish/position-mode` | 501 - not available | - |
| POST | `/api/v1/bullish/position-mode` | 501 - not available | - |

## Recommended Test Sequence

When testing on VPS with your client's keys:

1. `curl http://VPS_IP:8080/health` -- server is alive
2. `curl http://VPS_IP:8080/api/v1/bullish/instruments` -- Bullish connectivity works (public, no auth)
3. `curl http://VPS_IP:8080/api/v1/bullish/balance` -- authentication works (HMAC login + JWT)
4. `curl http://VPS_IP:8080/api/v1/bullish/orders` -- order listing works
5. Create a safe limit buy order far below market price, verify it shows in GET /orders
6. Cancel it, verify the cancellation response

## Architecture

```
Your Client (curl/bot)
    |
    v
[bullish-api wrapper]  :8080
    |-- /health              --> instant OK
    |-- /instruments         --> GET /v1/markets + /v1/assets (public)
    |-- /balance             --> GET /v1/accounts/asset + /v1/accounts/trading-accounts/{id}
    |-- /orders GET          --> GET /v2/orders
    |-- /orders POST         --> POST /v2/orders (V3CreateOrder, signed)
    |-- /orders DELETE       --> POST /v2/command (V3CancelOrder, signed)
    |-- /orders/all DELETE   --> POST /v2/command (V1CancelAllOrders, signed)
    |-- /positions           --> GET /v1/derivatives-positions
    |-- /trades              --> GET /v1/trades
    |
    v
[Bullish Exchange API]  api.exchange.bullish.com
```
