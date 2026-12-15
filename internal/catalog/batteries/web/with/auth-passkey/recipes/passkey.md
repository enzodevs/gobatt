# Passkey buttons

The browser steps are in `src/lib/passkey.ts`; the product draws the buttons.

- **Sign in:** beside the other form in `src/pages/signed-out.tsx`, when `passkeysSupported()`: `const signIn = usePasskeySignIn()` in the component, and a button whose press calls `signIn.mutate()`. When `passkeyDismissed(error)`, show no error: the person closed the prompt or has no passkey here.
- **Account page:** list `usePasskeys(account.id)` with name, creation and last use; `const add = useAddPasskey(account.id)`, whose button calls `add.mutate(name)` with a name like "Ana's phone"; `useRemovePasskey`, after a confirmation. For `passkeyAlreadyHere(error)` say that this device already has one.
- Adding needs a confirmed address: 403 `auth.passkey_unverified_email`.

Call `mutate` from a press. Browsers refuse the prompt otherwise. Passkeys need HTTPS or `localhost`, and the page's host must be the passkeys' domain or a subdomain of it.

Check by hand once: add a passkey, sign out, sign in with it, remove it, try again.
