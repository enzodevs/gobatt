import { createFileRoute, Link } from "@tanstack/react-router";
import { useState } from "react";
import { Button, Field, FormError, linkStyle } from "../controls";
import { useRequestReset } from "../lib/account";
import { emailProblem } from "../lib/account-input";
import { isStatus } from "../lib/api";
import { explain } from "../lib/explain";
import { FocusedPage } from "../pages/focused";

// Link the sign-in page here: <Link to="/account/forgot">Forgot your password?</Link>
export const Route = createFileRoute("/account/forgot")({ staticData: { public: true }, component: ForgotPassword });

function ForgotPassword() {
  const request = useRequestReset();
  const [email, setEmail] = useState("");
  const [checked, setChecked] = useState(false);
  const address = email.trim();
  const problem = isStatus(request.error, 422) ? "The server did not accept this address. Check it for typos." : emailProblem(address);

  return (
    <FocusedPage title={request.isSuccess ? "Check your email" : "Reset your password"}>
      {request.isSuccess ? (
        <>
          {/* The same words for every address: the page must not tell who has an account. */}
          <p className="mt-2 text-sm text-muted">
            If <strong className="break-words text-ink">{address}</strong> has an account, a link to set a new password is on its
            way. It works for a short time. If it does not arrive, look in your spam folder.
          </p>
          <Button look="quiet" className="mt-6 w-full" onClick={() => request.reset()}>
            Use another address
          </Button>
        </>
      ) : (
        <form
          noValidate
          className="mt-2 grid gap-5"
          onSubmit={(e) => {
            e.preventDefault();
            setChecked(true);
            if (request.isPending) return;
            if (emailProblem(address)) e.currentTarget.querySelector("input")?.focus();
            else request.mutate(address);
          }}
        >
          <p className="text-sm text-muted">We mail you a link to set a new one.</p>
          <Field
            label="Email"
            type="email"
            name="email"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              if (request.isError) request.reset();
            }}
            onBlur={() => setChecked(email !== "")}
            error={checked ? problem : undefined}
          />
          {request.isError && !isStatus(request.error, 422) && <FormError>{explain(request.error)}</FormError>}
          <Button type="submit" pending={request.isPending}>
            {request.isPending ? "Sending…" : "Send the link"}
          </Button>
        </form>
      )}
      <Link to="/" className={`${linkStyle} mt-3 text-sm`}>
        Back to sign in
      </Link>
    </FocusedPage>
  );
}
