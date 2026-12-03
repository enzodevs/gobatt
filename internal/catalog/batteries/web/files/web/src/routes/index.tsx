import { createFileRoute, Link } from "@tanstack/react-router";
import { ErrorState, Loading, Notice } from "../components";
import { useAccount, useWorkspaces } from "../lib/session";

export const Route = createFileRoute("/")({ component: Workspaces });

function Workspaces() {
  const account = useAccount();
  const workspaces = useWorkspaces(account.id);
  return (
    <section aria-labelledby="workspaces">
      <h1 id="workspaces" className="text-2xl font-semibold tracking-tight">
        Workspaces
      </h1>
      <div className="mt-6">
        {workspaces.isPending ? (
          <Loading label="Loading workspaces" />
        ) : workspaces.isError ? (
          <ErrorState error={workspaces.error} retry={() => void workspaces.refetch()} />
        ) : workspaces.data.length === 0 ? (
          <Notice title="No workspaces yet">You are not a member of any workspace.</Notice>
        ) : (
          <ul className="divide-y divide-line overflow-hidden rounded-lg border border-line bg-surface">
            {workspaces.data.map((w) => (
              <li key={w.id}>
                <Link
                  to="/workspaces/$workspace"
                  params={{ workspace: w.id }}
                  className="flex min-h-12 items-center px-4 py-3 font-medium hover:bg-canvas"
                >
                  <span className="truncate">{w.name}</span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  );
}
