# Send plain-text mail

Install `mail` for direct SMTP delivery or a private development mailbox. Call `Mailer.Send(ctx, recipient, subject, body)`. For a transactional outbox, install `jobs` and insert the job in the transaction that records the business event.

Password authentication installs both batteries. Brand account mail in `configure` in `cmd/server/app.go` by assigning `options.AccountEmail = func(purpose string) (string,string) { return "Member portal: "+purpose, "Use the private link below." }`. The worker appends the canonical fragment-token link. Test the delivered subject, body and retry link in a private mailbox.
