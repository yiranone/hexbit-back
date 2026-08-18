# Hexbit Backend

Go API for the `hexbit-front` compute console. It is a layered modular monolith backed by MySQL 8.

## Architecture

```text
cmd/api               process startup and graceful shutdown
internal/httpapi      HTTP routes, JSON contract, auth and middleware
internal/service      validation, authentication and business orchestration
internal/store        MySQL repositories and transactional workflows
internal/domain       shared domain models and errors
internal/database     connection pool and embedded migrations
config                JSON runtime configuration template and ignored local values
```

The service layer is split by business capability:

```text
internal/service/service.go         service dependencies and constructor
internal/service/auth.go            registration, login, profile and JWT
internal/service/console_state.go   persisted console state and revisions
internal/service/catalog.go         regions, offerings, models and resource groups
internal/service/ecs.go             instance creation and lifecycle
internal/service/order.go           order creation, payment and queries
internal/service/wallet.go          balance and transaction history
internal/service/api_key.go         API key lifecycle
internal/service/dashboard.go       dashboard aggregation
internal/service/common.go          shared IDs and error classification
```

The purchase workflow locks the order, offering and wallet rows. Balance deduction, stock deduction, instance creation, wallet history, order state and instance events commit together. API key secrets are returned once and only their SHA-256 digest is stored.

The interactive console state is stored per account in `console_states`. Every browser mutation uses an optimistic `revision` and commits the new JSON document together with an operation name and SHA-256 snapshot hash in `console_state_changes`. This provides atomic persistence for every console menu and a durable change trail while the prototype domain evolves.

GPU purchases use a two-step order flow. Creating an order stores an immutable price/configuration snapshot with `pending_payment`; paying it atomically marks the order `successful` and creates its instances.

## Frontend feature mapping

| Frontend area | Backend resources |
| --- | --- |
| Login and account | `/auth/*`, `/me` |
| All interactive console menus | `GET/PUT /console/state` with MySQL revision locking and change audit |
| Console overview | `/dashboard` |
| CPU/GPU marketplace | `/regions`, `/offerings` |
| Instance management | `/instances`, `/instances/{id}/actions/*` |
| Wallet and billing | `/wallet`, `/wallet/transactions` |
| Purchase orders | `/orders`, `/orders/{id}/pay` |
| Model API directory | `/models` |
| API keys | `/api-keys` |
| Monitoring/messages | `/console/state` |

The complete HTTP contract is in `openapi.yaml`.

## Local setup

Requires Go 1.23+ and MySQL 8.

```bash
cp config/config.example.json config/config.local.json
# Edit config/config.local.json with the local database and JWT values.
make migrate
make run
```

The API reads `config/config.local.json` by default. This file is ignored by Git and should contain local database credentials and a random JWT secret. `config/config.example.json` is safe to commit and contains placeholders only.

Set `CONFIG_FILE` to use a different JSON file. Every JSON setting can also be overridden through its existing environment variable, such as `DB_USER`, `DB_PASSWORD`, `JWT_SECRET`, or `HTTP_ADDR`; this is intended for containers and secret managers.

### Alibaba Cloud provider and unified billing

The default `billing_mode` is `platform`: customers pay the Hexbit wallet and
the platform Alibaba account pays Alibaba Cloud. Set `aliyun.enabled` to
`true` only after the platform account is ready. Use a RAM role (`role_arn`)
or the SDK ambient credential chain; access keys are supported only as a local
development fallback and must be injected through the private config file or
environment variables.

The provider maps catalog offering codes to Alibaba ECS instance types through
`aliyun.instance_type_map`. `default_image_id`, `default_vswitch_id`, and
`default_security_group_id` are provider-side IDs, not customer-facing names.
Migration `009_chongqing_offerings.sql` adds the `cq-c4`, `cq-c8`, `cq-a10`, and
`cq-a100` catalog codes used by the Chongqing console. The purchase API is the
source of truth for instance creation; the browser persists its display snapshot
only after that API returns successfully.
The migration `007_provider_control_plane.sql` adds provider resource IDs,
wallet reservations, and retryable resource operation records for later
reconciliation workers. With the provider disabled, the existing local
catalog remains available for safe development and automated tests.

Cloud resource routes are protected by the same bearer token as the console:
`/api/v1/cloud/vpcs`, `/api/v1/cloud/subnets`, `/api/v1/cloud/eips`,
`/api/v1/cloud/disks`, `/api/v1/cloud/security-groups`, and
`/api/v1/cloud/resources`. Mutating routes persist the platform-to-provider
ID mapping before returning the public ID to the browser. The browser should
use that public ID for subsequent delete, attach, detach, associate, and rule
operations.

Migration `003_development_admin.sql` creates the development-only login `admin` / `admin`. Remove or replace this weak credential before any production deployment.

Register a user:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"change-this-password","display_name":"Admin"}'
```

Use the returned access token:

```bash
curl http://localhost:8080/api/v1/dashboard \
  -H "Authorization: Bearer $ACCESS_TOKEN"
```

The browser origins default to `http://localhost:5173` and `http://127.0.0.1:5173`. Configure multiple origins as a comma-separated `CORS_ALLOWED_ORIGINS` value.

## Wallet safety

`POST /wallet/topups` directly credits development balances only when `ENABLE_DEMO_TOPUP=true`. Keep it disabled in production. A production deployment should credit wallets exclusively from a verified, idempotent payment-provider webhook.

## Commands

```bash
make test
make vet
make fmt
make migrate
make run
```

Health probes:

- `GET /health/live` checks the process.
- `GET /health/ready` checks MySQL connectivity.

## GitHub automatic build and deployment

The workflow in `.github/workflows/backend-cd.yml` provides two stages:

- Pull requests run formatting checks, `go vet`, race-enabled tests and a production compile.
- Pushes to the default branch build a `linux/amd64` Docker image, copy the compressed image archive to the server over SCP, and start it with Docker.
- The workflow can also be started manually from the default branch for a controlled redeploy.

Deployment runs from the default branch after the `production` environment's protection rules are satisfied. Configure these variables in the GitHub `production` environment:

| Variable | Example | Purpose |
| --- | --- | --- |
| `DEPLOY_HOST` | `api.example.com` | SSH target |
| `DEPLOY_USER` | `deploy` | SSH user with Docker access |
| `DEPLOY_SSH_PORT` | `22` | SSH port |
| `DEPLOY_PATH` | `/opt/hexbit-back` | Server deployment directory |
| `DEPLOY_APP_PORT` | `18080` | Loopback port exposed on the server |
| `DEPLOY_CONFIG_FILE` | `/opt/hexbit-back/config/config.local.json` | Server-side private JSON configuration |
| `DEPLOY_URL` | `https://api.example.com` | Optional GitHub environment URL |

Add these encrypted environment secrets:

- `DEPLOY_SSH_KEY`: private SSH key for the deployment user.

The target server requires Docker, curl and gzip. Place `config.local.json` at `DEPLOY_CONFIG_FILE` with mode `600`. The workflow transfers `hexbit-back.tar.gz` and `scripts/remote-deploy.sh`, loads the image locally on the server, starts a replacement container, and checks `/health/ready`. The previous container is restored automatically if startup or the database readiness check fails. GitHub Actions obtains the server host key with `ssh-keyscan`; pin the host key in a hardened runner if strict host verification is required.

## Production notes

- Run migrations as a separate deployment step and leave `MIGRATE_ON_START=false`.
- Mount the runtime JSON file outside the image and set `CONFIG_FILE`, or inject individual secrets as environment variables.
- Terminate TLS at the ingress and rotate the JWT and database credentials through a secret manager.
- Add rate limiting to login and registration at the gateway.
- Replace development top-ups with a signed payment webhook.
- Connect the frontend through a small typed API client instead of component-local mock state.
