import { useState } from "react";
import { ErrorState, Loading } from "../components";
import { Button, buttonStyles, FormError } from "../controls";
import { isCode } from "../lib/api";
import { authProblem } from "../lib/auth-problem";
import { explain } from "../lib/explain";
import { providerName, signInHref, useDisconnect, useIdentities, useProviders, useVisitProvider } from "../lib/providers";
import { useAccount } from "../lib/session";
import { Card } from "./card";
import type { Part } from "./parts";

const own = ["password", "code", "passkey"];

/** "Continue with Google" and the others, for pages/signed-out.tsx. */
export function ProviderLinks({ next }: { next?: string }) {
  const providers = useProviders();
  const problem = authProblem(window.location.search);
  return (
    <div className="grid gap-3">
      {problem && <FormError>{problem}</FormError>}
      {providers.data?.map((slug) => (
        <a key={slug} href={signInHref(slug, next)} className={`${buttonStyles.quiet} w-full`}>
          Continue with {providerName(slug)}
        </a>
      ))}
    </div>
  );
}

function Prove({ methods }: { methods: string[] }) {
  const providers = useProviders();
  const visit = useVisitProvider();
  if (providers.isPending) return <Loading label="Loading" />;
  if (providers.isError) return <ErrorState error={providers.error} retry={() => void providers.refetch()} />;
  const here = providers.data.filter((slug) => methods.includes(slug));
  return (
    <div className="grid gap-3">
      {here.map((slug) => (
        <Button key={slug} look="quiet" pending={visit.isPending} onClick={() => visit.mutate({ slug, purpose: "prove" })}>
          Confirm with {providerName(slug)}
        </Button>
      ))}
      {here.length === 0 && (
        <p className="text-sm">
          {methods
            .filter((m) => !own.includes(m))
            .map(providerName)
            .join(", ")}{" "}
          cannot confirm it in this browser. If there is no other way here, sign out and start again with another one.
        </p>
      )}
      {visit.isError && <FormError>{explain(visit.error)}</FormError>}
    </div>
  );
}

function Settings() {
  const account = useAccount();
  const providers = useProviders();
  const list = useIdentities(account.id);
  const visit = useVisitProvider();
  const disconnect = useDisconnect(account.id);
  const [asked, setAsked] = useState<string>();
  const connected = list.data ?? [];
  const missing = (providers.data ?? []).filter((slug) => !connected.some((c) => c.provider === slug));
  return (
    <Card title="Connected accounts">
      <p className="mt-1 text-sm text-muted">Each one opens this same account.</p>
      {list.isError && <FormError>{explain(list.error)}</FormError>}
      {connected.length > 0 && (
        <ul className="mt-4 divide-y divide-line border-y border-line">
          {connected.map((c) => (
            <li key={c.id} className="flex items-center gap-3 py-2">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{c.provider ? providerName(c.provider) : "No longer available"}</p>
                {c.email && <p className="truncate text-sm text-muted">{c.email}</p>}
              </div>
              <Button
                look="quiet"
                aria-label={`${asked === c.id ? "Yes, disconnect" : "Disconnect"} ${providerName(c.provider)}`}
                pending={disconnect.isPending && asked === c.id}
                onClick={() =>
                  asked === c.id ? disconnect.mutate(c.id, { onSettled: () => setAsked(undefined) }) : setAsked(c.id)
                }
              >
                {asked === c.id ? "Yes, disconnect" : "Disconnect"}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {missing.length > 0 && (
        <div className="mt-4 flex flex-wrap gap-3">
          {missing.map((slug) => (
            <Button key={slug} look="quiet" pending={visit.isPending} onClick={() => visit.mutate({ slug, purpose: "connect" })}>
              Connect {providerName(slug)}
            </Button>
          ))}
        </div>
      )}
      {(visit.isError || disconnect.isError) && (
        <div className="mt-3">
          <FormError>
            {isCode(disconnect.error, "auth.last_method")
              ? "This is your only way to sign in. Add another one before disconnecting it."
              : explain(visit.error ?? disconnect.error)}
          </FormError>
        </div>
      )}
    </Card>
  );
}

export const part: Part = { order: 40, proves: (methods) => methods.some((m) => !own.includes(m)), Prove, Settings };
