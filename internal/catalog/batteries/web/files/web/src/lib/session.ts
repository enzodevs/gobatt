import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, isStatus, unwrap } from "@/lib/api";

// Private data is keyed under the account, so signing out or switching account
// drops all of it with one removeQueries({ queryKey: ["account"] }).
export const keys = {
  me: ["me"] as const,
  account: ["account"] as const,
  workspaces: (account: string) => ["account", account, "workspaces"] as const,
  workspace: (account: string, workspace: string) => ["account", account, "workspace", workspace] as const,
  members: (account: string, workspace: string) => ["account", account, "workspace", workspace, "members"] as const,
};

/** The signed-in account, or null when nobody is signed in. */
export function useMe() {
  return useQuery({
    queryKey: keys.me,
    queryFn: async ({ signal }) => {
      try {
        return unwrap(await api.GET("/api/auth/me", { signal }));
      } catch (e) {
        if (isStatus(e, 401)) return null;
        throw e;
      }
    },
    staleTime: 5 * 60_000,
  });
}

export type Account = NonNullable<ReturnType<typeof useMe>["data"]>;

/** The signed-in account, for pages rendered inside the app shell (it renders them only then). */
export function useAccount(): Account {
  const account = useMe().data;
  if (!account) throw new Error("useAccount is for pages inside the signed-in shell");
  return account;
}

export function useWorkspaces(account: string) {
  return useQuery({
    queryKey: keys.workspaces(account),
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/workspaces", { signal })) ?? [],
  });
}

export function useWorkspace(account: string, workspace: string) {
  return useQuery({
    queryKey: keys.workspace(account, workspace),
    queryFn: async ({ signal }) =>
      unwrap(await api.GET("/api/workspaces/{workspace}", { params: { path: { workspace } }, signal })),
  });
}

/** Members and their roles; null when the caller's role may not see them (403). */
export function useMembers(account: string, workspace: string) {
  return useQuery({
    queryKey: keys.members(account, workspace),
    queryFn: async ({ signal }) => {
      try {
        return unwrap(await api.GET("/api/workspaces/{workspace}/members", { params: { path: { workspace } }, signal })) ?? [];
      } catch (e) {
        if (isStatus(e, 403)) return null;
        throw e;
      }
    },
  });
}

export function useSignOut() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const { response } = await api.POST("/api/auth/logout");
      if (!response.ok && response.status !== 401) throw new Error(response.statusText || `HTTP ${response.status}`);
    },
    onSuccess: () => {
      qc.removeQueries({ queryKey: keys.account });
      qc.setQueryData(keys.me, null);
    },
  });
}
