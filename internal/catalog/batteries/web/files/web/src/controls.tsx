import { type ComponentProps, useId, useState } from "react";

const base =
  "inline-flex min-h-11 items-center justify-center rounded-md px-4 text-sm font-medium transition-transform duration-100 active:scale-[0.98] aria-disabled:opacity-60 motion-reduce:transition-none motion-reduce:active:scale-100";

/** Class names for a button, or for a Link that acts as the page's next step. One primary per view. */
export const buttonStyles = {
  primary: `${base} bg-accent text-surface`,
  quiet: `${base} border border-line hover:bg-canvas`,
};

export const linkStyle = "inline-flex min-h-11 items-center font-medium text-accent underline underline-offset-4";

type ButtonProps = ComponentProps<"button"> & { look?: keyof typeof buttonStyles; pending?: boolean };

/** While pending it keeps keyboard focus and ignores presses, so nothing is sent twice. */
export function Button({ look = "primary", pending = false, className = "", onClick, ...props }: ButtonProps) {
  return (
    <button
      type="button"
      {...props}
      aria-disabled={pending || undefined}
      onClick={(e) => (pending ? e.preventDefault() : onClick?.(e))}
      className={`${buttonStyles[look]} ${className}`}
    />
  );
}

type FieldProps = ComponentProps<"input"> & { label: string; hint?: string; error?: string };

/** A labelled input. The hint and the error sit below it and are read out with it. */
export function Field({ label, hint, error, type, ...props }: FieldProps) {
  const id = useId();
  const [shown, setShown] = useState(false);
  const secret = type === "password";
  const described = [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(" ");
  return (
    <div>
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      <div className="relative mt-1.5">
        <input
          {...props}
          id={id}
          type={secret && shown ? "text" : type}
          aria-invalid={error ? true : undefined}
          aria-describedby={described || undefined}
          className={`min-h-11 w-full rounded-md border border-control bg-surface px-3 text-base aria-invalid:border-danger ${secret ? "pr-20" : ""}`}
        />
        {secret && (
          <button
            type="button"
            aria-label={shown ? "Hide password" : "Show password"}
            onClick={() => setShown(!shown)}
            className="absolute inset-y-0 right-0 min-w-11 rounded-md px-3 text-sm font-medium text-muted hover:text-ink"
          >
            {shown ? "Hide" : "Show"}
          </button>
        )}
      </div>
      {hint && (
        <p id={`${id}-hint`} className="mt-1.5 text-sm text-muted">
          {hint}
        </p>
      )}
      {error && (
        <p id={`${id}-error`} role="alert" className="mt-1.5 text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  );
}

/** Why the whole form or action failed. What was typed stays in place. */
export function FormError({ children }: { children: string }) {
  return (
    <p role="alert" className="text-sm text-danger">
      {children}
    </p>
  );
}
