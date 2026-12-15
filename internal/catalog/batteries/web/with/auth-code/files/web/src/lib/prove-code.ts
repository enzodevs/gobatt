import { useMutation } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { useMethodsChanged } from "./methods";

// Offline, fail at once instead of waiting unseen.
const networkMode = "always";

/** Mails the signed-in account a code that confirms a change. */
export function useRequestProof() {
  return useMutation({
    networkMode,
    mutationFn: async () => unwrap(await api.POST("/api/auth/prove/code/request")).request,
  });
}

export function useProveCode() {
  return useMutation({
    networkMode,
    mutationFn: async (body: { request: string; code: string }) => {
      unwrap(await api.POST("/api/auth/prove/code", { body }));
    },
  });
}

/** Mails a code to the address the account should have. Only the confirmation says whether it is free. */
export function useRequestAddress() {
  return useMutation({
    networkMode,
    mutationFn: async (email: string) => unwrap(await api.POST("/api/auth/email/request", { body: { email } })).request,
  });
}

export function useSetAddress() {
  const changed = useMethodsChanged();
  return useMutation({
    networkMode,
    mutationFn: async (body: { request: string; code: string }) => unwrap(await api.POST("/api/auth/email", { body })),
    onSettled: changed,
  });
}
