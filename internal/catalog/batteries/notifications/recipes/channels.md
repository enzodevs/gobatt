# Deliver outside the inbox

An inbox item can carry an optional resource UUID. Use kind to choose the product route; reauthorize the resource on open. The scoped `/notifications/unread` returns `{count}` for the current recipient.

External channels are off by default. Enable each deliberately and enqueue its own jobs listener in the command transaction (jobs/recipes/domain-event.md). Resolve destination by workspace and stable recipient/route ID in the handler. Recheck membership, access and current consent; on removal, opt-out or disabled configuration finish without sending. Keep credentials, addresses, bodies and capability URLs out of job arguments and logs.

- **Mail:** reuse the mail battery's Mailer.Send(ctx, to, subject, body) and SMTP settings. Resolve the current verified address and preferences; use the local development mailbox for tests.
- **Slack:** for a fixed consented team destination, POST a JSON text field to its [incoming webhook](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks/). Single-team deployments may mount SLACK_WEBHOOK_URL as a secret. Multi-workspace deployments resolve a workspace-owned credential; never fall back to another team's webhook. No DMs or OAuth here.
- **SMS:** require explicit opt-in, verified phone, approved sender and a spending limit. POST form fields To, From and Body to the trusted [Twilio Messages endpoint](https://www.twilio.com/docs/messaging/api/message-resource) using the account's configured credentials over HTTPS. Suppress opt-outs before dialing. Inbound replies and delivery receipts are separate product work.

Use a deadline and a no-redirect HTTP client; close responses. Retry transient timeouts, 429 and 5xx with bounded backoff; honor Retry-After or defer delivery until eligible. Invalid destinations and credentials need correction, not repeated sends: return jobs.Permanent with a sanitized error. Acceptance is not receipt or read. A crash after acceptance may duplicate an external send. Test with fake sinks: revoked consent makes no call and a transient provider outage retries only that channel.
