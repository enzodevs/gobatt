import { useState } from "react";
import { Button, Field, FormError } from "../controls";
import { isCode, isStatus } from "../lib/api";
import { explain } from "../lib/explain";
import { useProveCode, useRequestAddress, useRequestProof, useSetAddress } from "../lib/prove-code";
import { useMe } from "../lib/session";
import { digits } from "../lib/sign-in-code";
import { Card } from "./card";
import type { Part } from "./parts";

type Typed = { pending: boolean; error: Error | null; reset: () => void; send: (code: string) => void; label: string };

function CodeForm({ pending, error, reset, send, label }: Typed) {
  const [code, setCode] = useState("");
  const wrong = isCode(error, "auth.invalid_code");
  return (
    <form
      noValidate
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (pending) return;
        if (code.length === 6) send(code);
        else e.currentTarget.querySelector("input")?.focus();
      }}
    >
      <Field
        label="Code"
        name="code"
        inputMode="numeric"
        autoComplete="one-time-code"
        required
        autoFocus
        hint="Six digits, in the newest mail."
        value={code}
        onChange={(e) => {
          setCode(digits(e.target.value));
          if (error) reset();
        }}
        error={wrong ? "Wrong or expired. Check the newest mail, or send a new code." : undefined}
      />
      {error && !wrong && <FormError>{explain(error)}</FormError>}
      <Button type="submit" pending={pending}>
        {label}
      </Button>
    </form>
  );
}

function Prove({ done }: { done: () => void }) {
  const ask = useRequestProof();
  const prove = useProveCode();
  if (ask.isSuccess)
    return (
      <div className="grid gap-3">
        <CodeForm
          key={ask.data}
          label="Confirm with the code"
          pending={prove.isPending}
          error={prove.error}
          reset={prove.reset}
          send={(code) => prove.mutate({ request: ask.data, code }, { onSuccess: done })}
        />
        <Button look="quiet" onClick={() => ask.reset()}>
          Send a new code
        </Button>
      </div>
    );
  return (
    <div className="grid gap-3">
      <Button look="quiet" pending={ask.isPending} onClick={() => ask.mutate()}>
        {ask.isPending ? "Sending…" : "Mail me a code"}
      </Button>
      {ask.isError && <FormError>{explain(ask.error)}</FormError>}
    </div>
  );
}

function Settings() {
  const me = useMe().data;
  const ask = useRequestAddress();
  const save = useSetAddress();
  const [email, setEmail] = useState("");
  const address = email.trim();
  if (ask.isSuccess && !save.isSuccess)
    return (
      <Card title="Email">
        <p className="mt-1 mb-4 text-sm text-muted">
          We sent a code to <strong className="break-words text-ink">{ask.variables}</strong>.
        </p>
        <CodeForm
          key={ask.data}
          label="Use this address"
          pending={save.isPending}
          error={save.error}
          reset={save.reset}
          send={(code) => save.mutate({ request: ask.data, code })}
        />
        <Button look="quiet" className="mt-3 w-full" onClick={() => ask.reset()}>
          Use another address
        </Button>
      </Card>
    );
  return (
    <Card title="Email">
      <p role="status" className="mt-1 text-sm text-muted">
        {me?.email ? (
          <>
            You sign in with codes mailed to <strong className="break-words text-ink">{me.email}</strong>.
          </>
        ) : (
          "You have none yet. With one you can get back in if you lose the way you use now."
        )}
      </p>
      <form
        noValidate
        className="mt-4 grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (ask.isPending) return;
          save.reset();
          if (address) ask.mutate(address);
          else e.currentTarget.querySelector("input")?.focus();
        }}
      >
        <Field
          label={me?.email ? "New address" : "Email"}
          type="email"
          name="email"
          autoComplete="email"
          autoCapitalize="none"
          spellCheck={false}
          required
          value={email}
          onChange={(e) => {
            setEmail(e.target.value);
            if (ask.isSuccess || ask.isError) ask.reset();
          }}
          error={isStatus(ask.error, 422) ? "The server did not accept this address. Check it for typos." : undefined}
        />
        {ask.isError && !isStatus(ask.error, 422) && <FormError>{explain(ask.error)}</FormError>}
        <Button type="submit" look="quiet" className="justify-self-start" pending={ask.isPending}>
          {ask.isPending ? "Sending…" : "Send a code there"}
        </Button>
      </form>
    </Card>
  );
}

export const part: Part = { order: 10, proves: (methods) => methods.includes("code"), Prove, Settings };
