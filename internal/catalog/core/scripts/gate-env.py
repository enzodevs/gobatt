"""Start a gate subprocess with literal project settings and trusted host tooling."""
import os
from pathlib import Path
import sys

HOST_KEYS = """CI HOME PATH TMPDIR XDG_CACHE_HOME XDG_RUNTIME_DIR DOCKER_CONFIG DOCKER_HOST
DOCKER_CONTEXT DOCKER_CERT_PATH DOCKER_TLS_VERIFY GOPATH GOMODCACHE GOCACHE GOPROXY
GOSUMDB GOTOOLCHAIN GOBATT_OFFLINE npm_config_offline HTTP_PROXY HTTPS_PROXY NO_PROXY
http_proxy https_proxy no_proxy SSL_CERT_FILE SSL_CERT_DIR LANG LC_ALL USER""".split()

# gobatt:only backend
PROJECT_KEYS = set("""COMPOSE_PROJECT_NAME POSTGRES_USER POSTGRES_PASSWORD POSTGRES_DB
POSTGRES_PORT POSTGRES_FSYNC DATABASE_URL TEST_DATABASE_ADMIN_URL APP_PROFILE HTTP_ADDR PUBLIC_URL COOKIE_SECURE SESSION_COOKIE_NAME SESSION_LIFETIME TRUSTED_PROXIES ACCOUNT_EMAIL_KEY
TIKA_PORT TIKA_URL JOB_CONCURRENCY WORKER_IN_SERVER AI_SYSTEM_PROMPT OIDC_ISSUER OIDC_SLUG OIDC_CLIENT_ID OIDC_CLIENT_SECRET GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET
AI_MODEL AI_MODELS AI_EMBEDDING_MODEL RETRIEVAL_STRATEGY RETRIEVAL_LANGUAGE BLOB_URL STRIPE_WEBHOOK_SECRET STRIPE_CONNECT_WEBHOOK_SECRET STRIPE_WORKSPACE_ID STRIPE_API_KEY SIGNED_LINK_KEYS_FILE
DEV_MAIL_DIR SMTP_HOST SMTP_PORT SMTP_USER SMTP_PASSWORD MAIL_FROM WEBHOOK_SECRET
WEBHOOK_WORKSPACE_ID WEBHOOK_DELIVERY_URL WEBHOOK_DELIVERY_SECRET""".split())

# gobatt:end-only
env = {key: os.environ[key] for key in HOST_KEYS if key in os.environ}
# gobatt:only backend
for name in (".env.example", ".env"):
    for line in Path(name).read_text().splitlines():
        key, sep, value = line.partition("=")
        if sep and key in PROJECT_KEYS:
            if len(value) >= 2 and value[0] == value[-1] and value[0] in ("'", '"'):
                value = value[1:-1]
            env[key] = value
env.update(AI_FAKE="1", GOWORK="off", COMPOSE_DISABLE_ENV_FILE="1")
# gobatt:end-only
# gobatt:only gate
env.update(GOWORK="off")
# gobatt:end-only
# Compile alike in every directory, so copies of a project share the build cache.
# Set here and never inherited: a flag such as -skip would change the verdict.
env["GOFLAGS"] = "-trimpath"
os.execvpe(sys.argv[1], sys.argv[1:], env)
