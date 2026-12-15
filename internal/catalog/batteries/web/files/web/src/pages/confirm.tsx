import { ErrorState, Loading } from "../components";
import { useMethods, useMethodsChanged } from "../lib/methods";
import { parts } from "../security/parts";

/** Asks the signed-in person to prove who they are: before a sensitive change, or as the second step of a sign-in. */
export function Confirm({ why }: { why: string }) {
  const methods = useMethods();
  const changed = useMethodsChanged();
  if (methods.isPending) return <Loading label="Loading" />;
  if (methods.isError) return <ErrorState error={methods.error} retry={() => void methods.refetch()} />;
  const second = methods.data.then.length > 0;
  const names = second ? methods.data.then : methods.data.ready;
  const usable = parts.filter((p) => p.proves(names));
  return (
    <div>
      <p className="mt-2 text-pretty text-sm text-muted">{why}</p>
      {usable.length === 0 && (
        <p className="mt-4 text-sm">There is no way to confirm it here. Sign out and in again, then come back.</p>
      )}
      <div className="mt-6 grid gap-6">
        {usable.map((p) => (
          <p.Prove key={p.order} methods={names} done={() => void changed()} />
        ))}
      </div>
    </div>
  );
}
