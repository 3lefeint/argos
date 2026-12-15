# Changelog

All notable changes to this project are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- `SECURITY.md`: how to report a vulnerability.

### Changed

- The image on ghcr is public; the deployment needs no pull secret.

## [1.0.0] - 2026-12-15

First release of Argos.

### Added

- Price fetch from Galaxus through the gateway query `productDetailPageQuery`: base price and all volume discount tiers.
  Only offers sold by Galaxus itself are tracked; products offered by marketplace sellers only get no price. The query hash
  is read from a product page when the gateway rejects the stored one.
- Price series in TimescaleDB, product catalog in MySQL/MariaDB with schema migrations at start.
- Grafana alert rules for price drops, provisioned when a new product is added.
- Cron jobs for the price fetch and for new products.
- HTTP API with an OpenAPI description, shown at `/api/docs`; 60 requests per minute and client IP (`/healthz` exempt).
- JSON logs on stdout (`log/slog`): one summary line per price fetch, per-product lines with `DEBUG=true`, health checks at debug level.
- Configuration by environment variables (`README.md`).
- `Dockerfile`, Kustomize manifests in `deploy/` and a GitHub Actions workflow (`go vet`, `go test -race`, image
  `ghcr.io/3lefeint/argos` on pushes to `master` and on `v*` tags).
