import { useState } from "react";
import { Button, Field, FormError } from "../controls";
import { passwordProblem } from "../lib/account-input";
import { isCode } from "../lib/api";
import { explain } from "../lib/explain";
import { useMethods } from "../lib/methods";
import { useProvePassword, useSetPassword } from "../lib/prove-password";
import { useMe } from "../lib/session";
import { Card } from "./card";
import type { Part } from "./parts";

function Prove({ done }: { done: () => void }) {
  const prove = useProvePassword();
  const [password, setPassword] = useState("");
  const wrong = isCode(prove.error, "auth.invalid_credentials");
  return (
    <form
      noValidate
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (prove.isPending) return;
        if (password) prove.mutate(password, { onSuccess: done });
        else e.currentTarget.querySelector("input")?.focus();
      }}
    >
      <Field
        label="Password"
        type="password"
        name="password"
        autoComplete="current-password"
        required
        value={password}
        onChange={(e) => {
          setPassword(e.target.value);
          if (prove.isError) prove.reset();
        }}
        error={wrong ? "Wrong password." : undefined}
      />
      {prove.isError && !wrong && <FormError>{explain(prove.error)}</FormError>}
      <Button type="submit" pending={prove.isPending}>
        {prove.isPending ? "Checking…" : "Confirm with password"}
      </Button>
    </form>
  );
}

function Settings() {
  const me = useMe().data;
  const has = useMethods().data?.ready.includes("password");
  const save = useSetPassword();
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);
  if (!me?.email)
    return (
      <Card title="Password">
        <p className="mt-1 text-sm text-muted">Add an email address first: you sign in with both.</p>
      </Card>
    );
  return (
    <Card title="Password">
      <p className="mt-1 text-sm text-muted">
        {has ? "Changing it signs you out on every other device." : "You have none yet. With one you can also sign in with your email and password."}
      </p>
      <form
        noValidate
        className="mt-4 grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          setChecked(true);
          if (save.isPending) return;
          if (passwordProblem(password)) e.currentTarget.querySelector<HTMLInputElement>("input[name=password]")?.focus();
          else
            save.mutate(password, {
              onSuccess: () => {
                setPassword("");
                setChecked(false);
              },
            });
        }}
      >
        {/* Tells password managers whose password this is. */}
        <input type="email" name="username" autoComplete="username" value={me.email} readOnly hidden />
        <Field
          label={has ? "New password" : "Choose a password"}
          type="password"
          name="password"
          autoComplete="new-password"
          required
          hint="At least 12 characters. A short sentence works well."
          value={password}
          onChange={(e) => {
            setPassword(e.target.value);
            if (save.isSuccess || save.isError) save.reset();
          }}
          error={checked ? passwordProblem(password) : undefined}
        />
        {save.isError && <FormError>{explain(save.error)}</FormError>}
        <div className="flex items-center gap-3">
          <Button type="submit" look="quiet" pending={save.isPending}>
            {save.isPending ? "Saving…" : "Save password"}
          </Button>
          <p role="status" className="text-sm text-muted">
            {save.isSuccess ? "Password saved." : ""}
          </p>
        </div>
      </form>
    </Card>
  );
}

export const part: Part = { order: 20, proves: (methods) => methods.includes("password"), Prove, Settings };
