import { FocusedPage } from "./focused";

export function SignedOut() {
  return (
    <FocusedPage title="You are signed out">
      {/* Replace with the product's sign-in: a password form or an OIDC redirect. */}
      <p className="mt-2 text-sm text-muted">Sign in to see your workspaces.</p>
    </FocusedPage>
  );
}
