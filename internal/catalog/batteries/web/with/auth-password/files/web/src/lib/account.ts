import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { keys } from "./session";

// "always": offline, a request fails at once and the page says so. By default
// it would wait unseen and be sent when the connection returns.
const networkMode = "always";

/** Confirms the address the mailed token was sent to. The answer auth.password_required asks for a password too. */
export function useVerifyEmail() {
  const qc = useQueryClient();
  return useMutation({
    networkMode,
    mutationFn: async (body: { token: string; password?: string }) => {
      unwrap(await api.POST("/api/auth/verify", { body }));
    },
    onSuccess: () => void qc.invalidateQueries({ queryKey: keys.me }),
  });
}

/** Mails the signed-in account a new confirmation link. */
export function useResendVerification() {
  return useMutation({
    networkMode,
    mutationFn: async () => {
      unwrap(await api.POST("/api/auth/resend-verification"));
    },
  });
}

/** Mails a reset link. The answer is the same whether or not the address has an account. */
export function useRequestReset() {
  return useMutation({
    networkMode,
    mutationFn: async (email: string) => {
      unwrap(await api.POST("/api/auth/request-reset", { body: { email } }));
    },
  });
}

/** Sets a new password with a mailed token. The server ends every session of the account. */
export function useResetPassword() {
  const qc = useQueryClient();
  return useMutation({
    networkMode,
    mutationFn: async (body: { token: string; password: string }) => {
      unwrap(await api.POST("/api/auth/reset", { body }));
    },
    onSuccess: () => {
      qc.removeQueries({ queryKey: keys.account });
      void qc.invalidateQueries({ queryKey: keys.me });
    },
  });
}
