# Account pages: confirm email, reset password

`auth-password` mails links to `PUBLIC_URL/account/verify#<token>` and `PUBLIC_URL/account/reset#<token>`. The starter serves them, plus `/account/forgot`, which asks for a reset link. All three are public, so they open signed out. Edit their words and look freely; keep the paths, or the mailed links break. Set `PUBLIC_URL` to the origin that serves the app (Vite's in development).

**Do this in a new product**
1. Link the sign-in form to the reset request: `<Link to="/account/forgot">Forgot your password?</Link>`.
2. A sign-up form posts to `/api/auth/register`, which answers 204 with no body for every address, taken or free. Post the same credentials to login next: a new account signs in at once. With `RequireVerifiedEmail`, ask for the address only, post a random password (it is not kept) and show "check your mail, only the newest link works": `/account/verify` then asks for the password.
3. In the shell (`routes/__root.tsx`), if the product wants confirmed addresses, show one line while `account.verified` is false, with `<Link to="/account/verify">Confirm your email</Link>`. That page sends a new link to a signed-in account.

4. `/account/security` shows every installed way of signing in, behind a fresh proof: see `security.md`.

**Keep when you edit**
- The token stays in the URL fragment: never send it in a query string, log it or store it.
- Confirming takes a press. Mail scanners open links, and React runs effects twice in development; either would spend a token that works once.
- `/account/forgot` says the same words for every address, so it does not tell who has an account.
- A 400 means the link expired or was used: offer a new one. A 429 or a lost connection keeps what was typed.
- Hooks are in `lib/account.ts`; input rules and their test in `lib/account-input.ts`.

**In another language.** Besides `src/routes` and `src/pages`, the starter's words are in `components.tsx`, `controls.tsx`, `lib/explain.ts` (and its test) and `lib/account-input.ts`. Set `lang` and the title in `index.html`, and `APP_NAME` in `lib/title.ts`, which arrives as "App". `explain` shows the API's English `detail`: translate by `code`. The mail is English too until you set `options.AccountEmail`.

**After upgrading a project that edited its pages.** `routes/__root.tsx` is yours, so the upgrade leaves it alone and the new pages sit behind your sign-in until you let public routes through. With your own root component still named `Shell`:

```tsx
import { useIsPublicRoute } from "../lib/public-route";

export const Route = createRootRoute({ component: Root, notFoundComponent: NotFound });

function Root() {
  return useIsPublicRoute() ? <Outlet /> : <Shell />;
}
```

The new pages draw input borders with the color token `control`. If you edited `web/src/index.css`, copy `--color-control` (light and dark) from `.gobatt/base/web/src/index.css`.

A page your project already had at the same file path is kept as it is. If another file under `src/routes` serves the same URL, delete one of the two.

Check by hand once: sign up, open the mailed link signed out, confirm, then open it again and see the expired state.
