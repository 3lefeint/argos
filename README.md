# Argos

Argos tracks product prices in online shops and stores them as time series. It is a Go service: it fetches the prices,
writes them to TimescaleDB, keeps the product catalog in MySQL/MariaDB and provisions Grafana alert rules for price drops.

## Components

- Go service: `cmd/argos`, `internal/`, `pkg/`
- MySQL/MariaDB: product catalog, schema migrated at start
- TimescaleDB (PostgreSQL): price series, table `prices` (`resources/psql/init.sql`)
- Grafana: alert rules, provisioned when a new product is added

Prices come from Galaxus (gateway query `productDetailPageQuery`, all volume discount tiers). Only offers sold by Galaxus
itself are tracked.

## Configuration

All settings are environment variables. For local runs they are read from `.env/.env` and then `.env/local.env`
(`.env/prod.env` if `PRODUCTION=true`); the folder holds credentials and is never committed.

| Variable | Purpose |
| -------- | ------- |
| `PRODUCTION` | `true` in production |
| `APP_NAME`, `VERSION`, `PORT`, `DEBUG` | service name, version, HTTP port, debug logging |
| `DB_HOST`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | MySQL/MariaDB catalog (`host:port`) |
| `TIMESCALE_DSN` | PostgreSQL URL of the price database |
| `GALAXUS_URL` | Galaxus base URL, default `https://www.galaxus.ch` |
| `GRAFANA_URL`, `GRAFANA_TOKEN`, `GRAFANA_FOLDER_UID`, `GRAFANA_PG_DS_UID` | alert provisioning |
| `CRON_RUN_HOURLY`, `CRON_RUN_NEW_PRODUCT` | cron schedules of the price fetch and of new products |
| `SCRAPE_DELAY_MS` | pause between two products, default 5000 |

## Build and test

```
go vet ./...
go test ./...
go run ./cmd/argos
docker build -t argos .
```

## API

The running service shows its API at `/api/docs` (Swagger UI); the specification is
`api/openapi-spec/openapi.yml`, and a test checks it against the routes.

## Deployment

Kubernetes manifests and the required ConfigMap and Secret are described in [deploy/README.md](deploy/README.md).
The GitHub Actions workflow builds `ghcr.io/3lefeint/argos` on pushes to `master` and on `v*` tags.

## License

MIT, see [LICENSE](LICENSE).
