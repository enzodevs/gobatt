import { useMutation } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { useMethodsChanged } from "./methods";

// Offline, fail at once instead of waiting unseen.
const networkMode = "always";

/** Shows again, with the password, that the signed-in person is still there. */
export function useProvePassword() {
  return useMutation({
    networkMode,
    mutationFn: async (password: string) => {
      unwrap(await api.POST("/api/auth/prove/password", { body: { password } }));
    },
  });
}

/** Gives the signed-in account its first password, or a new one, which signs out every other device. */
export function useSetPassword() {
  const changed = useMethodsChanged();
  return useMutation({
    networkMode,
    mutationFn: async (password: string) => {
      unwrap(await api.POST("/api/auth/password", { body: { password } }));
    },
    onSettled: changed,
  });
}
