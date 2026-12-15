import { useState } from "react";
import { Button, Field, FormError } from "../controls";
import { isStatus } from "../lib/api";
import { isCode } from "../lib/error-code";
import { explain } from "../lib/explain";
import { digits, useCodeSignIn, useRequestCode } from "../lib/sign-in-code";
import { FocusedPage } from "./focused";

/** Address, then the mailed code. Render it from pages/signed-out.tsx. */
export function CodeSignIn() {
  const request = useRequestCode();
  const [email, setEmail] = useState("");
  const address = email.trim();

  if (request.isSuccess)
    return (
      <FocusedPage title="Check your email">
        <p className="mt-2 text-sm text-muted">
          We sent a code to <strong className="break-words text-ink">{address}</strong>. If it does not arrive, look in your spam
          folder.
        </p>
        <TypeCode key={request.data} request={request.data} />
        <Button look="quiet" className="mt-3 w-full" onClick={() => request.reset()}>
          Use another address or send a new code
        </Button>
      </FocusedPage>
    );
  return (
    <FocusedPage title="Sign in">
      <form
        noValidate
        className="mt-2 grid gap-5"
        onSubmit={(e) => {
          e.preventDefault();
          if (request.isPending) return;
          if (address) request.mutate(address);
          else e.currentTarget.querySelector("input")?.focus();
        }}
      >
        <p className="text-sm text-muted">We mail you a code. No password needed.</p>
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
          error={isStatus(request.error, 422) ? "The server did not accept this address. Check it for typos." : undefined}
        />
        {request.isError && !isStatus(request.error, 422) && <FormError>{explain(request.error)}</FormError>}
        <Button type="submit" pending={request.isPending}>
          {request.isPending ? "Sending…" : "Send the code"}
        </Button>
      </form>
    </FocusedPage>
  );
}

function TypeCode({ request }: { request: string }) {
  const signIn = useCodeSignIn();
  const [code, setCode] = useState("");
  const wrong = isCode(signIn.error, "auth.invalid_code");
  const useLink = isCode(signIn.error, "auth.code_use_link");
  return (
    <form
      noValidate
      className="mt-6 grid gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        if (signIn.isPending) return;
        if (code.length === 6) signIn.mutate({ request, code });
        else e.currentTarget.querySelector("input")?.focus();
      }}
    >
      <Field
        label="Code"
        name="code"
        inputMode="numeric"
        autoComplete="one-time-code"
        required
        hint="Six digits."
        value={code}
        onChange={(e) => {
          setCode(digits(e.target.value));
          if (signIn.isError) signIn.reset();
        }}
        error={wrong ? "Wrong or expired. Check the newest mail, or send a new code." : undefined}
      />
      {signIn.isError && !wrong && (
        <FormError>
          {useLink ? "Too many wrong codes for this address today. Open the link in the newest mail instead." : explain(signIn.error)}
        </FormError>
      )}
      <Button type="submit" pending={signIn.isPending}>
        {signIn.isPending ? "Signing in…" : "Sign in"}
      </Button>
    </form>
  );
}
