import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { keys } from "./session";

// Offline, fail at once instead of waiting unseen.
const networkMode = "always";

/** Mails a code and a link. The answer is the same whether or not the address has an account. */
export function useRequestCode() {
  return useMutation({
    networkMode,
    mutationFn: async (email: string) => unwrap(await api.POST("/api/auth/code/request", { body: { email } })).request,
  });
}

function useEntered() {
  const qc = useQueryClient();
  return () => {
    // Another account may have been open in this browser.
    qc.removeQueries({ queryKey: keys.account });
    return qc.invalidateQueries({ queryKey: keys.me });
  };
}

/** Signs in with the typed code and the request it was mailed for. */
export function useCodeSignIn() {
  const onSuccess = useEntered();
  return useMutation({
    networkMode,
    mutationFn: async (body: { request: string; code: string }) => unwrap(await api.POST("/api/auth/code/login", { body })),
    onSuccess,
  });
}

/** Signs in with the token of the mailed link, which works once. */
export function useLinkSignIn() {
  const onSuccess = useEntered();
  return useMutation({
    networkMode,
    mutationFn: async (token: string) => unwrap(await api.POST("/api/auth/code/link", { body: { token } })),
    onSuccess,
  });
}

/** The six digits of what was typed or pasted, such as "123 456". */
export const digits = (typed: string) => typed.replace(/\D/g, "").slice(0, 6);
