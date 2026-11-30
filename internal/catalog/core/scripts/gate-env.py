"""Start a gate subprocess with literal project settings and trusted host tooling."""
import os
from pathlib import Path
import sys

HOST_KEYS = """HOME PATH TMPDIR XDG_CACHE_HOME XDG_RUNTIME_DIR DOCKER_CONFIG DOCKER_HOST
DOCKER_CONTEXT DOCKER_CERT_PATH DOCKER_TLS_VERIFY GOPATH GOMODCACHE GOCACHE GOPROXY
GOSUMDB GOTOOLCHAIN GOBATT_OFFLINE npm_config_offline HTTP_PROXY HTTPS_PROXY NO_PROXY
http_proxy https_proxy no_proxy SSL_CERT_FILE SSL_CERT_DIR LANG LC_ALL USER""".split()

PROJECT_KEYS = set("""COMPOSE_PROJECT_NAME POSTGRES_USER POSTGRES_PASSWORD POSTGRES_DB
POSTGRES_PORT DATABASE_URL TEST_DATABASE_ADMIN_URL APP_PROFILE HTTP_ADDR PUBLIC_URL COOKIE_SECURE ACCOUNT_EMAIL_KEY
TIKA_PORT TIKA_URL WORKER_IN_SERVER CHAT_SYSTEM_PROMPT CHAT_DAILY_TURN_LIMIT GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET
CHAT_MODEL CHAT_MODELS AI_EMBEDDING_MODEL BLOB_URL STRIPE_WEBHOOK_SECRET STRIPE_WORKSPACE_ID STRIPE_API_KEY
DEV_MAIL_DIR SMTP_HOST SMTP_PORT SMTP_USER SMTP_PASSWORD MAIL_FROM WEBHOOK_SECRET
WEBHOOK_WORKSPACE_ID WEBHOOK_DELIVERY_URL WEBHOOK_DELIVERY_SECRET""".split())

env = {key: os.environ[key] for key in HOST_KEYS if key in os.environ}
for name in (".env.example", ".env"):
    for line in Path(name).read_text().splitlines():
        key, sep, value = line.partition("=")
        if sep and key in PROJECT_KEYS:
            if len(value) >= 2 and value[0] == value[-1] and value[0] in ("'", '"'):
                value = value[1:-1]
            env[key] = value
env.update(AI_FAKE="1", GOWORK="off", COMPOSE_DISABLE_ENV_FILE="1")
os.execvpe(sys.argv[1], sys.argv[1:], env)
