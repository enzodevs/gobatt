# The security page

`/account/security` shows every way the signed-in person may enter: address, password, passkeys, connected accounts. The header's address links to it. Each installed sign-in battery adds its file to `src/security/`, and the page shows whatever exports a `part`.

- **Proof first.** Without a recent proof (`options.ProofWindow`, ten minutes) the page asks for one of the ready methods. It locks by itself when the proof expires.
- **Second step.** When `options.SignIn` asks for one, the shell shows the same question (`src/pages/confirm.tsx`) until it is answered. `routes/__root.tsx` is yours: after an upgrade, copy that branch from `.gobatt/base/web/src/routes/__root.tsx`.
- **A method of your own:** add `src/security/badge.tsx` exporting `part` with `order`, `proves`, `Prove` and, if it can be changed, `Settings`. Register the method on the server with `Offer`.
- **Elsewhere in the product:** a change whose input embeds `auth.Proved` answers 403 `auth.proof_required`. Show `<Confirm why="..." />` in its place, keep what was typed, and let the person send it again.
- **Providers:** `ProviderLinks` from `src/security/providers.tsx` draws the "Continue with" links for `src/pages/signed-out.tsx` and explains a failed return. Follow each provider's button rules before launch.

Words are in these files and in `src/lib/auth-problem.ts`.

Check by hand once: sign in one way, add another, sign out, enter with the new one, then try to remove the last.
