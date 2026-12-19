# Deploy with Compose behind a proxy that already exists

Use this on a host that already runs a reverse proxy (Caddy, nginx, Traefik) for other sites, where Kamal's own proxy cannot take ports 80 and 443.

## compose.yaml on the host

```yaml
services:
  db:
    image: postgres:19.0-alpine3.25   # use the pgvector image when `vector` is installed
    environment: { POSTGRES_USER: app, POSTGRES_DB: app, POSTGRES_PASSWORD: "${POSTGRES_PASSWORD}" }
    volumes: [db:/var/lib/postgresql]
    healthcheck: { test: ["CMD", "pg_isready", "-U", "app"], interval: 5s, retries: 20 }
  app:
    image: acme:1
    env_file: .env
    ports: ["127.0.0.1:3100:8080"]        # loopback only: the proxy is the way in
    volumes: [blobs:/blobs]
    depends_on: { db: { condition: service_healthy } }
  migrate:
    image: acme:1
    entrypoint: ["/migrate"]
    env_file: .env
    depends_on: { db: { condition: service_healthy } }
    profiles: [ops]
volumes: { db: {}, blobs: {} }
networks:        # a fixed address, so TRUSTED_PROXIES survives `docker compose down`
  default: { ipam: { config: [{ subnet: 10.203.0.0/24, gateway: 10.203.0.1 }] } }
```

A database that already runs keeps the major version of its image (`postgres:18.7-alpine`): the image of another refuses to start on its data. To move, stop the app, `docker compose exec db pg_dumpall -U app > all.sql`, start the new image on a new volume and load the file with `psql`. The code needs nothing from 19.

`.env` on the host (mode 600) holds every variable of `.env.example` that the installed batteries need, with production values:

```sh
POSTGRES_PASSWORD=...                # read by the compose file for the db service
DATABASE_URL=postgres://app:...@db:5432/app?sslmode=disable
APP_PROFILE=production
HTTP_ADDR=0.0.0.0:8080
PUBLIC_URL=https://acme.example.com
COOKIE_SECURE=true
SESSION_COOKIE_NAME=__Host-session   # new deployments: changing it signs everyone out
TRUSTED_PROXIES=10.203.0.1           # the gateway above: a proxy on the host calls from it
ACCOUNT_EMAIL_KEY=...                # openssl rand -hex 32, when auth-password is installed
BLOB_URL=file:///blobs?create_dir=true&dir_file_mode=0700&no_tmp_dir=true
```

Point the existing proxy at `127.0.0.1:3100` and let it keep terminating TLS. It must set `X-Forwarded-For` (Caddy and Traefik do by default; nginx needs `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for`).

If Compose says the subnet overlaps, choose another free one in both places. An existing project takes the new network with `docker compose down && docker compose up -d`; volumes stay. If the proxy is itself a container, put `app` on its network and trust that network's subnet instead.

## The image runs as user 65532

The image is distroless `nonroot`. A new named volume is owned by root, so the server cannot write blobs until it is handed over once:

```sh
docker run --rm -v acme_blobs:/blobs busybox chown 65532:65532 /blobs   # the volume name is <project>_blobs
```

## Ship and start

```sh
docker build -t acme:1 . && docker save acme:1 | ssh host docker load     # or push to a registry
docker compose run --rm migrate && docker compose up -d app
curl -fsS https://acme.example.com/ready                                  # 204
```

Every command under `cmd/` is in the image under its directory name: run a product console in `cmd/console` with `docker compose run --rm --entrypoint /console app <command>`.

For a public demonstration without real mail or payments, see recipe `demo`.

## Verification

`/ready` answers 204 through the proxy; after you open the site, the last `docker compose logs app` lines with `"msg":"request"` show your public address as `client`, not a private one; a blob upload survives `docker compose up -d --force-recreate app`.
