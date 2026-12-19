# Deploy with Kamal

Kamal (MIT, a Ruby CLI run on your machine or CI, never linked into the app) builds the project's `Dockerfile`, pushes it to a registry and swaps containers behind `kamal-proxy` with zero downtime. Install it with `gem install kamal` and run `kamal init`.

## config/deploy.yml

```yaml
service: acme
image: registry.example.com/acme
servers:
  web: [203.0.113.10]
proxy:
  host: acme.example.com
  ssl: true                 # kamal-proxy terminates TLS (Let's Encrypt)
  app_port: 8080
  healthcheck: { path: /ready }
env:
  clear:
    APP_PROFILE: production
    HTTP_ADDR: 0.0.0.0:8080
    PUBLIC_URL: https://acme.example.com
    SESSION_COOKIE_NAME: __Host-session   # new deployments: changing it signs everyone out
    TRUSTED_PROXIES: 172.16.0.0/12   # the Docker networks kamal-proxy calls from
  secret: [DATABASE_URL]    # add GEMINI_API_KEY, STRIPE_* … as installed
accessories:
  db:
    image: postgres:19.0-alpine3.25   # use the pgvector image when `vector` is installed
    host: 203.0.113.10
    env: { secret: [POSTGRES_PASSWORD] }
    directories: [data:/var/lib/postgresql]
```

A database that already runs keeps the major version of its image and its mount: the image of another refuses its data (recipe `shared-host` has the move).

`TRUSTED_PROXIES` is required behind any proxy: without it every visitor counts as the proxy's address and they all share one rate limit. List only addresses that nothing but your proxy can use. To check, open the site: `client` in the app's `request` log lines must be your public address. On a host with many Docker networks it may be outside `172.16.0.0/12`.

Put secrets in `.kamal/secrets` (read from your password manager, never committed). Every variable in `.env.example` that the installed batteries need must appear under `env`.

## Migrations

Run them as a separate step before the new version boots, in `.kamal/hooks/pre-deploy`:

```sh
#!/bin/sh
kamal app exec --primary --version="$KAMAL_VERSION" /migrate
```

The migrator takes a Postgres session lock, so a second concurrent run waits instead of racing. Migrations must stay compatible with the version still running (add columns before using them, drop them a release later).

## Several servers

List more hosts under `servers.web`. Sessions, jobs and rate limits that must be global live in Postgres; blobs need `BLOB_URL=s3://…` because the local `file://` bucket is per host. Run workers on separate hosts with a `workers` role and `WORKER_IN_SERVER=false` on web hosts. Prefer a managed Postgres over the accessory once you need backups and failover.

## Verification

`kamal deploy` on a staging host, then `curl -fsS https://<host>/ready` returns 204, a second deploy keeps serving during the swap, and `kamal rollback <previous>` restores the prior version.
