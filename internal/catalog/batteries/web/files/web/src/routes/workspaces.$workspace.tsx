import { createFileRoute, Link } from "@tanstack/react-router";
import { ErrorState, Loading, Notice } from "../components";
import { linkStyle } from "../controls";
import { isStatus } from "../lib/api";
import { useAccount, useMembers, useWorkspace } from "../lib/session";
import { usePageTitle } from "../lib/title";

export const Route = createFileRoute("/workspaces/$workspace")({ component: WorkspacePage });

function WorkspacePage() {
  const account = useAccount();
  const id = Route.useParams().workspace;
  const workspace = useWorkspace(account.id, id);
  usePageTitle(workspace.data?.name ?? "Workspace");

  if (workspace.isPending) return <Loading label="Loading workspace" />;
  if (isStatus(workspace.error, 404, 422))
    return (
      <Notice title="Workspace not found">
        It does not exist or you are not a member.{" "}
        <Link to="/" className={linkStyle}>
          Your workspaces
        </Link>
      </Notice>
    );
  if (workspace.isError) return <ErrorState error={workspace.error} retry={() => void workspace.refetch()} />;
  return (
    <section aria-labelledby="workspace">
      <Link to="/" className="inline-flex min-h-11 items-center text-sm text-muted hover:text-ink">
        ← Workspaces
      </Link>
      <h1 id="workspace" className="truncate text-2xl font-semibold tracking-tight">
        {workspace.data.name}
      </h1>
      <Members account={account.id} workspace={id} />
    </section>
  );
}

function Members({ account, workspace }: { account: string; workspace: string }) {
  const members = useMembers(account, workspace);
  return (
    <div className="mt-8">
      <h2 className="text-sm font-semibold text-muted">Members</h2>
      <div className="mt-3">
        {members.isPending ? (
          <Loading label="Loading members" />
        ) : members.isError ? (
          <ErrorState error={members.error} retry={() => void members.refetch()} />
        ) : members.data === null ? (
          <Notice title="Members are visible to owners and admins" />
        ) : (
          <ul className="divide-y divide-line rounded-lg border border-line bg-surface">
            {members.data.map((m) => (
              <li key={m.user} className="flex min-h-12 items-center gap-2 px-4 py-2">
                <span className="min-w-0 truncate">{m.email ?? "No email"}</span>
                {m.user === account && <span className="shrink-0 text-muted">(you)</span>}
                <span className="ml-auto rounded-full border border-line px-2 py-0.5 text-xs font-medium capitalize text-muted">
                  {m.role}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
