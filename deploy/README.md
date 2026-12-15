# Deploy

Kustomize manifests for one environment.

- `base` - Deployment (one replica, `Recreate`, because the cron jobs run in the process), Service, Ingress (class `nginx`)
- `overlays/prod` - namespace `argos`, image tag `latest` (set by release tags)

Render with `kubectl kustomize deploy/overlays/prod`.

MariaDB (product catalog) and TimescaleDB (prices) are external. The ConfigMap and the Secret must exist in the namespace
before the first start; every key becomes an environment variable.

| Object | Kind | Keys |
| ------ | ---- | ---- |
| `argos-config` | ConfigMap | `PRODUCTION=true`, `APP_NAME`, `PORT=54321`, `VERSION`, `DEBUG`, `DB_HOST`, `DB_NAME`, `DB_USER`, `GALAXUS_URL` (optional), `GRAFANA_URL`, `GRAFANA_FOLDER_UID`, `GRAFANA_PG_DS_UID`, `CRON_RUN_HOURLY`, `CRON_RUN_NEW_PRODUCT`, `SCRAPE_DELAY_MS` |
| `argos-secrets` | Secret | `DB_PASSWORD`, `TIMESCALE_DSN`, `GRAFANA_TOKEN` |

The MariaDB schema is migrated by the app at start, so `DB_USER` needs `CREATE`, `ALTER`, `DROP` and `INDEX` on its
database besides the data rights. The TimescaleDB tables must exist (`resources/psql/init.sql`).

The ingress host is a placeholder (`argos.example.com`); set the real one in a local overlay outside the repository:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - ../path/to/argos/deploy/overlays/prod
patches:
  - target: {kind: Ingress, name: argos}
    patch: |-
      - op: replace
        path: /spec/rules/0/host
        value: argos.example.com
  - target: {kind: Deployment, name: argos}
    patch: |-
      - op: add
        path: /spec/template/spec/imagePullSecrets
        value: [{name: ghcr}]
```

The pull secret is needed while the package on ghcr is private:

```
kubectl -n argos create secret docker-registry ghcr --docker-server=ghcr.io --docker-username=<user> --docker-password=<token>
```

Apply with `kubectl apply -k <overlay dir>`, then check `kubectl -n argos rollout status deploy/argos` and
`https://<host>/healthz`.

## Image and CI

`.github/workflows/ci.yml` runs `go vet` and `go test -race`, and pushes `ghcr.io/<owner>/argos` on pushes to `master`
(tags `master` and `sha-<short>`) and on `v*` tags (version tag and `latest`).
