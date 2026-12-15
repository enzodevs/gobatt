import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { useMethodsChanged } from "./methods";
import { keys } from "./session";

const names: Record<string, string> = { google: "Google", github: "GitHub", apple: "Apple" };

/** "Google" for "google". Add the providers your product brings. */
export const providerName = (slug: string) => names[slug] ?? slug.charAt(0).toUpperCase() + slug.slice(1);

/** The providers this server has credentials for. */
export function useProviders() {
  return useQuery({
    queryKey: ["providers"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/auth/providers", { signal })).providers,
    staleTime: Number.POSITIVE_INFINITY,
  });
}

/** Where a "Continue with" link goes. A plain link, not a router one: the provider's page is another site. */
export const signInHref = (slug: string, next = "/") => `/api/auth/${slug}?next=${encodeURIComponent(next)}`;

/** Leaves for the provider to connect it to the signed-in account, or to prove who is there; it comes back to this page. */
export function useVisitProvider() {
  return useMutation({
    networkMode: "always",
    mutationFn: async ({ slug, purpose }: { slug: string; purpose: "connect" | "prove" }) => {
      const next = window.location.pathname;
      const params = { path: { provider: slug } };
      const { url } = unwrap(await api.POST("/api/auth/providers/{provider}/go", { params, body: { purpose, next } }));
      window.location.assign(url);
    },
  });
}

const identities = (account: string) => [...keys.account, account, "identities"] as const;

export function useIdentities(account: string) {
  return useQuery({
    queryKey: identities(account),
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/auth/identities", { signal })),
  });
}

export function useDisconnect(account: string) {
  const qc = useQueryClient();
  const changed = useMethodsChanged();
  return useMutation({
    mutationFn: async (identity: string) => {
      unwrap(await api.DELETE("/api/auth/identities/{identity}", { params: { path: { identity } } }));
    },
    onSettled: () => Promise.all([changed(), qc.invalidateQueries({ queryKey: identities(account) })]),
  });
}
