import { createFileRoute, Link, useLocation } from "@tanstack/react-router";
import { useState } from "react";
import { Button, buttonStyles, Field, FormError } from "../controls";
import { useResetPassword } from "../lib/account";
import { passwordProblem } from "../lib/account-input";
import { isStatus } from "../lib/api";
import { explain } from "../lib/explain";
import { FocusedPage } from "../pages/focused";

// The password reset mail links to /account/reset#<token>.
export const Route = createFileRoute("/account/reset")({ staticData: { public: true }, component: ResetPassword });

function ResetPassword() {
  const token = useLocation({ select: (l) => l.hash });
  return <Reset key={token} token={token} />;
}

function Reset({ token }: { token: string }) {
  const reset = useResetPassword();
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);
  const refused = isStatus(reset.error, 400);
  // The form checks the password first, so a 422 is about the link.
  const broken = !token || isStatus(reset.error, 422);

  if (reset.isSuccess)
    return (
      <FocusedPage title="Password changed">
        <p className="mt-2 text-sm text-muted">We signed you out everywhere. Sign in with the new password.</p>
        <Link to="/" className={`${buttonStyles.primary} mt-6 w-full`}>
          Sign in
        </Link>
      </FocusedPage>
    );
  if (refused || broken)
    return (
      <FocusedPage title={refused ? "This link no longer works" : "This link is incomplete"}>
        <p className="mt-2 text-sm text-muted">
          {refused
            ? "It expired or was already used. A link works once, and only for a short time."
            : "Open it again from the mail, or ask for a new one."}
        </p>
        <Link to="/account/forgot" className={`${buttonStyles.primary} mt-6 w-full`}>
          Send a new link
        </Link>
      </FocusedPage>
    );
  return (
    <FocusedPage title="Set a new password">
      <form
        noValidate
        className="mt-6 grid gap-5"
        onSubmit={(e) => {
          e.preventDefault();
          setChecked(true);
          if (reset.isPending) return;
          if (passwordProblem(password)) e.currentTarget.querySelector("input")?.focus();
          else reset.mutate({ token, password });
        }}
      >
        <Field
          label="New password"
          type="password"
          name="password"
          autoComplete="new-password"
          required
          hint="At least 12 characters. A short sentence works well."
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          onBlur={() => setChecked(password !== "")}
          error={checked ? passwordProblem(password) : undefined}
        />
        {reset.isError && <FormError>{explain(reset.error)}</FormError>}
        <Button type="submit" pending={reset.isPending}>
          {reset.isPending ? "Saving…" : "Save password"}
        </Button>
      </form>
    </FocusedPage>
  );
}
