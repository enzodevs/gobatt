import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { keys } from "./session";

const methods = [...keys.account, "methods"] as const;

/** How this account can prove itself, what a half-done sign-in still needs, and until when changes ask for no new proof. */
export function useMethods() {
  return useQuery({
    queryKey: methods,
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/auth/methods", { signal })),
    // Ask again when the proof expires, so the page locks by itself.
    refetchInterval: (q) => {
      const until = q.state.data?.proved_until;
      return until ? Math.max(1000, Date.parse(until) - Date.now() + 500) : false;
    },
  });
}

/** Call it after a proof or a change to the ways of signing in. */
export function useMethodsChanged() {
  const qc = useQueryClient();
  return () => Promise.all([qc.invalidateQueries({ queryKey: methods }), qc.invalidateQueries({ queryKey: keys.me })]);
}
