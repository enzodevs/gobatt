import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link, Outlet, Route, Routes } from "react-router";
import { ErrorState, Loading } from "./components";
import { NotFound } from "./pages/not-found";
import { SignedOut } from "./pages/signed-out";
import { WorkspacePage } from "./pages/workspace";
import { Workspaces } from "./pages/workspaces";
import { keys, useMe, useSignOut } from "./lib/session";

export function App() {
  return (
    <Routes>
      <Route element={<Shell />}>
        <Route index element={<Workspaces />} />
        <Route path="workspaces/:workspace" element={<WorkspacePage />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  );
}

function Shell() {
  const me = useMe();
  const qc = useQueryClient();
  const signOut = useSignOut();
  const account = me.data;
  useEffect(() => {
    // Nobody signed in (expired session, another tab signed out): forget private data.
    if (account === null) qc.removeQueries({ queryKey: keys.account });
  }, [account, qc]);

  if (me.isPending) return <Loading label="Loading your account" />;
  if (me.isError) return <ErrorState error={me.error} retry={() => void me.refetch()} />;
  if (!account) return <SignedOut />;
  return (
    <div className="min-h-dvh">
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex max-w-4xl items-center gap-4 px-4 py-3">
          <Link to="/" className="rounded font-semibold tracking-tight">
            App
          </Link>
          <span className="ml-auto min-w-0 truncate text-sm text-muted" title={account.email}>
            {account.email}
          </span>
          <button
            type="button"
            onClick={() => signOut.mutate()}
            disabled={signOut.isPending}
            className="min-h-11 rounded-md border border-line px-3 text-sm font-medium hover:bg-canvas disabled:opacity-60"
          >
            {signOut.isPending ? "Signing out…" : "Sign out"}
          </button>
        </div>
        {signOut.isError && (
          <p role="alert" className="mx-auto max-w-4xl px-4 pb-3 text-sm text-danger">
            Could not sign out: {signOut.error.message}. Try again.
          </p>
        )}
      </header>
      <main className="mx-auto max-w-4xl px-4 py-8">
        <Outlet context={account} />
      </main>
    </div>
  );
}
