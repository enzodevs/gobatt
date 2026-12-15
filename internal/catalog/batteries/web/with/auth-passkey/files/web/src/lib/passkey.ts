import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, unwrap } from "./api";
import { useMethodsChanged } from "./methods";
import { keys } from "./session";

/** False in an old browser or on a page without HTTPS: hide the passkey buttons. */
export const passkeysSupported = () =>
  typeof PublicKeyCredential !== "undefined" && typeof PublicKeyCredential.parseRequestOptionsFromJSON === "function";

/** True when the person closed the browser's prompt, or no passkey fits: say nothing, or offer another way in. */
export const passkeyDismissed = (error: unknown) =>
  error instanceof DOMException && (error.name === "NotAllowedError" || error.name === "AbortError");

/** True when this device already holds a passkey of the account. */
export const passkeyAlreadyHere = (error: unknown) => error instanceof DOMException && error.name === "InvalidStateError";

function answer(credential: Credential | null) {
  if (!(credential instanceof PublicKeyCredential)) throw new DOMException("no passkey was chosen", "NotAllowedError");
  return credential.toJSON();
}

/** Opens the browser's passkey prompt and signs in. Call it from a press. */
export function usePasskeySignIn() {
  const qc = useQueryClient();
  return useMutation({
    networkMode: "always",
    mutationFn: async () => {
      const { publicKey } = unwrap(await api.POST("/api/auth/passkey-login/options"));
      const options = PublicKeyCredential.parseRequestOptionsFromJSON(publicKey as PublicKeyCredentialRequestOptionsJSON);
      const credential = answer(await navigator.credentials.get({ publicKey: options }));
      return unwrap(await api.POST("/api/auth/passkey-login", { body: { credential } }));
    },
    onSuccess: () => {
      qc.removeQueries({ queryKey: keys.account });
      return qc.invalidateQueries({ queryKey: keys.me });
    },
  });
}

const passkeys = (account: string) => [...keys.account, account, "passkeys"] as const;

export function usePasskeys(account: string) {
  return useQuery({
    queryKey: passkeys(account),
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/auth/passkeys", { signal })) ?? [],
  });
}

/** Creates a passkey on this device for the signed-in account. name helps its owner tell them apart. */
export function useAddPasskey(account: string) {
  const qc = useQueryClient();
  const changed = useMethodsChanged();
  return useMutation({
    networkMode: "always",
    mutationFn: async (name: string) => {
      const { publicKey } = unwrap(await api.POST("/api/auth/passkeys/options"));
      const options = PublicKeyCredential.parseCreationOptionsFromJSON(publicKey as PublicKeyCredentialCreationOptionsJSON);
      const credential = answer(await navigator.credentials.create({ publicKey: options }));
      return unwrap(await api.POST("/api/auth/passkeys", { body: { name, credential } }));
    },
    onSettled: () => Promise.all([changed(), qc.invalidateQueries({ queryKey: passkeys(account) })]),
  });
}

export function useRemovePasskey(account: string) {
  const qc = useQueryClient();
  const changed = useMethodsChanged();
  return useMutation({
    mutationFn: async (passkey: string) => {
      unwrap(await api.DELETE("/api/auth/passkeys/{passkey}", { params: { path: { passkey } } }));
    },
    onSettled: () => Promise.all([changed(), qc.invalidateQueries({ queryKey: passkeys(account) })]),
  });
}
