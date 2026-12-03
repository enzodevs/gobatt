export function SignedOut() {
  return (
    <main className="grid min-h-dvh place-items-center px-4">
      <div className="w-full max-w-sm rounded-xl border border-line bg-surface p-8 shadow-sm">
        <h1 className="text-xl font-semibold tracking-tight">You are signed out</h1>
        {/* Replace with the product's sign-in: a password form or an OIDC redirect. */}
        <p className="mt-2 text-sm text-muted">Sign in to see your workspaces.</p>
      </div>
    </main>
  );
}
