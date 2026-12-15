import { createFileRoute } from "@tanstack/react-router";
import { ErrorState, Loading } from "../components";
import { FormError } from "../controls";
import { authProblem } from "../lib/auth-problem";
import { useMethods } from "../lib/methods";
import { usePageTitle } from "../lib/title";
import { Confirm } from "../pages/confirm";
import { parts } from "../security/parts";

export const Route = createFileRoute("/account/security")({ component: Security });

/** How the person signs in. Changes need a recent proof, so the page starts by asking for one. */
function Security() {
  usePageTitle("Sign-in and security");
  const methods = useMethods();
  const problem = authProblem(window.location.search);
  return (
    <section aria-labelledby="security" className="mx-auto max-w-xl">
      <h1 id="security" className="text-2xl font-semibold tracking-tight">
        Sign-in and security
      </h1>
      {problem && (
        <div className="mt-4">
          <FormError>{problem}</FormError>
        </div>
      )}
      {methods.isPending ? (
        <Loading label="Loading" />
      ) : methods.isError ? (
        <ErrorState error={methods.error} retry={() => void methods.refetch()} />
      ) : methods.data.proved_until ? (
        <div className="mt-6 grid gap-6">
          {parts.map((p) => p.Settings && <p.Settings key={p.order} />)}
        </div>
      ) : (
        <div className="max-w-sm">
          <Confirm why="Confirm it is you before changing how you sign in." />
        </div>
      )}
    </section>
  );
}
