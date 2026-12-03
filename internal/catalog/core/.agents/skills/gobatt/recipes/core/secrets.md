# Configure the app without handling its secrets

A coding agent that can read a file, decrypt it or run code with a value injected has that value. A command that hides output only keeps it out of the transcript. Separate custody instead of trusting a wrapper.

Declare every setting once: read it through `internal/platform/env` in the package that uses it and add the name, with an empty or synthetic value and a one-line comment, to `.env.example`. That file is the contract: names and meaning, never real values. Development, tests and `gobatt check` run on synthetic credentials and fakes (`AI_FAKE=1`, local mail, provider fixtures); a test that needs a real credential belongs to an operator's run, not the gate.

Real values live outside the checkout in the team's existing store (SOPS with age, 1Password, Infisical, the deploy tool's secrets) and reach only the deployed process, injected by an operator or CI identity the agent does not hold. Prefer a `*_FILE` variable naming a mounted file over the value itself, as `GEMINI_API_KEY_FILE` does. When a setting is missing, the agent names the variable and what it is for; a person provisions it. The agent then verifies by status only: the app boots, or the boot error names the missing key.

Never print, log, commit or paste a secret, a prefix, a length or a hash of one; never pass one in a command argument; never read `.env`, a key file or a process environment to "check" a value. Log names, not values, and keep provider error bodies out of logs when they may echo credentials.

## Verification

Boot with one required setting unset and assert the error names the variable and no value. Run the test suite with every real credential variable unset and expect it to pass. Emit a synthetic canary from a failing test and assert it appears in no committed file; search the repository for the canary before committing.
