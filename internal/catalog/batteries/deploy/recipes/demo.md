# Run a public demonstration without real providers

The `local` profile refuses anything but loopback, and `production` refuses fake providers on purpose. Keep `APP_PROFILE=production` and point each provider at a stand-in beside the app: the mail catcher below, and the test mode of the payment provider. A switch that fakes a provider in production is product code: name it for what it is, default it off and test that it stays off.

## Mail catcher

Production mail needs SMTP with STARTTLS and a certificate the app trusts. In the directory of `compose.yaml` (recipe `shared-host`), with bash, make one for a catcher named `mailpit`. It can vouch for nothing else:

```bash
mkdir -p certs
openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -subj /CN=mailpit -config <(printf '[req]\ndistinguished_name=dn\nx509_extensions=ext\n[dn]\n[ext]\nsubjectAltName=DNS:mailpit\nbasicConstraints=critical,CA:FALSE\n') -keyout certs/mailpit-key.pem -out certs/mailpit.pem
chmod 600 certs/mailpit-key.pem && chmod 644 certs/mailpit.pem
```

Add to `compose.yaml`:

```yaml
services:
  mailpit:                 # no `ports`: its inbox opens every account
    image: axllent/mailpit:v1.34.1
    environment: { MP_SMTP_TLS_CERT: /certs/mailpit.pem, MP_SMTP_TLS_KEY: /certs/mailpit-key.pem, MP_SMTP_REQUIRE_STARTTLS: "true", MP_MAX_MESSAGES: "500" }
    volumes: [./certs:/certs:ro]
  app:                     # add to what is there
    environment: { SSL_CERT_FILE: /certs/mailpit.pem }
    volumes: [./certs/mailpit.pem:/certs/mailpit.pem:ro]
```

`SSL_CERT_FILE` belongs to the `app` service only. The image's public authorities stay trusted, because Go also reads `/etc/ssl/certs`.

In `.env`, without `DEV_MAIL_DIR`:

```sh
SMTP_HOST=mailpit        # the name in the certificate
SMTP_PORT=1025
SMTP_USER=
SMTP_PASSWORD=
```

Then `docker compose up -d`, and read the mail on the host:

```sh
docker compose exec mailpit wget -qO- http://localhost:8025/api/v1/messages        # the list
docker compose exec mailpit wget -qO- http://localhost:8025/api/v1/message/latest  # the newest, with its text
```

Say on the demonstration's pages that its mail reaches nobody.

## Verification

Make the app send a message: the list shows it. `docker compose ps` shows no `->` in the ports of `mailpit`. Without `SSL_CERT_FILE` the app's log says `certificate signed by unknown authority` and the list stays empty.
