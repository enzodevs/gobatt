import { useMutation } from "@tanstack/react-query";
import { api, unwrap } from "./api";

/** Asks for one of the signed-in account's passkeys, to show that its owner is still there. Call it from a press. */
export function useProvePasskey() {
  return useMutation({
    networkMode: "always",
    mutationFn: async () => {
      const { publicKey } = unwrap(await api.POST("/api/auth/prove/passkey/options"));
      const options = PublicKeyCredential.parseRequestOptionsFromJSON(publicKey as PublicKeyCredentialRequestOptionsJSON);
      const chosen = await navigator.credentials.get({ publicKey: options });
      if (!(chosen instanceof PublicKeyCredential)) throw new DOMException("no passkey was chosen", "NotAllowedError");
      unwrap(await api.POST("/api/auth/prove/passkey", { body: { credential: chosen.toJSON() } }));
    },
  });
}
