import { useState } from "react";
import { Button, Field, FormError } from "../controls";
import { isCode } from "../lib/api";
import { explain } from "../lib/explain";
import {
  passkeyAlreadyHere,
  passkeyDismissed,
  passkeysSupported,
  useAddPasskey,
  usePasskeys,
  useRemovePasskey,
} from "../lib/passkey";
import { useProvePasskey } from "../lib/prove-passkey";
import { useAccount } from "../lib/session";
import { Card } from "./card";
import type { Part } from "./parts";

const day = (date: string) => new Date(date).toLocaleDateString(undefined, { dateStyle: "medium" });

function Prove({ done }: { done: () => void }) {
  const prove = useProvePasskey();
  return (
    <div className="grid gap-3">
      <Button look="quiet" pending={prove.isPending} onClick={() => prove.mutate(undefined, { onSuccess: done })}>
        {prove.isPending ? "Waiting for your device…" : "Confirm with a passkey"}
      </Button>
      {prove.isError && !passkeyDismissed(prove.error) && <FormError>{explain(prove.error)}</FormError>}
    </div>
  );
}

function Settings() {
  const account = useAccount();
  const list = usePasskeys(account.id);
  const add = useAddPasskey(account.id);
  const remove = useRemovePasskey(account.id);
  const [name, setName] = useState("");
  const [asked, setAsked] = useState<string>();
  return (
    <Card title="Passkeys">
      <p className="mt-1 text-sm text-muted">Sign in with your fingerprint, face or device PIN, without typing anything.</p>
      {list.isError && <FormError>{explain(list.error)}</FormError>}
      {!!list.data?.length && (
        <ul className="mt-4 divide-y divide-line border-y border-line">
          {list.data.map((p) => (
            <li key={p.id} className="flex items-center gap-3 py-2">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{p.name}</p>
                <p className="text-sm text-muted">
                  Added {day(p.created_at)}
                  {p.used_at ? `, last used ${day(p.used_at)}` : ", not used yet"}
                </p>
              </div>
              <Button
                look="quiet"
                aria-label={asked === p.id ? `Yes, remove ${p.name}` : `Remove ${p.name}`}
                pending={remove.isPending && asked === p.id}
                onClick={() => (asked === p.id ? remove.mutate(p.id, { onSettled: () => setAsked(undefined) }) : setAsked(p.id))}
              >
                {asked === p.id ? "Yes, remove" : "Remove"}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {remove.isError && (
        <div className="mt-3">
          <FormError>
            {isCode(remove.error, "auth.last_method")
              ? "This is your only way to sign in. Add another one before removing it."
              : explain(remove.error)}
          </FormError>
        </div>
      )}
      {passkeysSupported() ? (
        <form
          noValidate
          className="mt-4 grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            if (!add.isPending) add.mutate(name.trim() || "Passkey", { onSuccess: () => setName("") });
          }}
        >
          <Field
            label="Name for this device"
            name="passkey"
            maxLength={80}
            placeholder="Work laptop"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          {add.isError && !passkeyDismissed(add.error) && (
            <FormError>{passkeyAlreadyHere(add.error) ? "This device already has a passkey for your account." : explain(add.error)}</FormError>
          )}
          <Button type="submit" look="quiet" className="justify-self-start" pending={add.isPending}>
            {add.isPending ? "Waiting for your device…" : "Add a passkey"}
          </Button>
        </form>
      ) : (
        <p className="mt-4 text-sm">This browser cannot create passkeys.</p>
      )}
    </Card>
  );
}

export const part: Part = { order: 30, proves: (methods) => passkeysSupported() && methods.includes("passkey"), Prove, Settings };
