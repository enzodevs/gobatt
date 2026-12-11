import { useQueryClient } from "@tanstack/react-query";
import { createRootRoute, Link, Outlet, useLocation } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import { ErrorState, Loading } from "../components";
import { Button } from "../controls";
import { explain } from "../lib/explain";
import { useIsPublicRoute } from "../lib/public-route";
import { keys, useMe, useSignOut } from "../lib/session";
import { APP_NAME } from "../lib/title";
import { Crash } from "../pages/crash";
import { NotFound } from "../pages/not-found";
import { SignedOut } from "../pages/signed-out";

export const Route = createRootRoute({ component: Root, notFoundComponent: NotFound, errorComponent: Crash });

// Every page needs an account unless its route sets staticData: { public: true }.
function Root() {
  return useIsPublicRoute() ? <Outlet /> : <Shell />;
}

function Shell() {
  const me = useMe();
  const qc = useQueryClient();
  const signOut = useSignOut();
  const account = me.data;
  const main = useRef<HTMLElement>(null);
  const path = useLocation({ select: (l) => l.pathname });
  const shown = useRef(path);
  useEffect(() => {
    // A new page: move focus to it, or keyboard and screen reader users stay on the link they followed.
    if (shown.current === path) return;
    shown.current = path;
    main.current?.focus({ preventScroll: true });
  }, [path]);
  useEffect(() => {
    // Nobody signed in (expired session, another tab signed out): forget private data.
    if (account === null) qc.removeQueries({ queryKey: keys.account });
  }, [account, qc]);

  if (me.isPending) return <Loading label="Loading your account" />;
  if (me.isError) return <ErrorState error={me.error} retry={() => void me.refetch()} />;
  if (!account) return <SignedOut />;
  return (
    <div className="min-h-dvh">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:bg-surface focus:p-3">
        Skip to content
      </a>
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex max-w-4xl items-center gap-4 px-4 py-3">
          <Link to="/" className="inline-flex min-h-11 items-center rounded font-semibold tracking-tight">
            {APP_NAME}
          </Link>
          <span className="ml-auto min-w-0 truncate text-sm text-muted" title={account.email}>
            {account.email}
          </span>
          <Button look="quiet" className="shrink-0" pending={signOut.isPending} onClick={() => signOut.mutate()}>
            {signOut.isPending ? "Signing out…" : "Sign out"}
          </Button>
        </div>
        {signOut.isError && (
          <p role="alert" className="mx-auto max-w-4xl px-4 pb-3 text-sm text-danger">
            Could not sign out: {explain(signOut.error)}
          </p>
        )}
      </header>
      <main id="main" ref={main} tabIndex={-1} className="mx-auto max-w-4xl px-4 py-8 outline-none">
        <Outlet />
      </main>
    </div>
  );
}
