# Queue a transactional email

Model a River job containing an opaque resource ID. In the worker, load the current recipient and verify that the event still applies. Use internal/platform/mail.Mailer.Send. Insert the job in the same transaction as the business event.

Exercise delivery into a private temporary mailbox. Check the body and recipient there and verify that neither appears in structured logs. Run `gobatt check`.
