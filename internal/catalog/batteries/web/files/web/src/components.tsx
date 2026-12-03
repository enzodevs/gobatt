import type { ReactNode } from "react";

export function Loading({ label }: { label: string }) {
  return (
    <p role="status" className="p-8 text-center text-sm text-muted">
      {label}…
    </p>
  );
}

export function ErrorState({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <div role="alert" className="mx-auto max-w-md p-8 text-center">
      <p className="font-medium">Something went wrong</p>
      <p className="mt-1 text-sm text-muted">{error.message}</p>
      <button type="button" onClick={retry} className="mt-4 min-h-11 rounded-md bg-accent px-4 text-sm font-medium text-surface">
        Try again
      </button>
    </div>
  );
}

export function Notice({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="rounded-lg border border-dashed border-line p-8 text-center">
      <p className="font-medium">{title}</p>
      {children && <div className="mt-1 text-sm text-muted">{children}</div>}
    </div>
  );
}
