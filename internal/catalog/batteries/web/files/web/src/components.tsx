import type { ReactNode } from "react";
import { Button } from "./controls";
import { explain } from "./lib/explain";

/** Fades in after a moment, so a fast answer never flashes a message. */
export function Loading({ label }: { label: string }) {
  return (
    <p role="status" className="loading p-8 text-center text-sm text-muted">
      {label}…
    </p>
  );
}

export function ErrorState({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <div role="alert" className="mx-auto max-w-md p-8 text-center">
      <p className="font-medium">Could not load this</p>
      <p className="mt-1 text-pretty text-sm text-muted">{explain(error)}</p>
      <Button className="mt-4" onClick={retry}>
        Try again
      </Button>
    </div>
  );
}

export function Notice({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="rounded-lg border border-dashed border-line p-8 text-center">
      <p className="font-medium">{title}</p>
      {children && <div className="mt-1 text-pretty text-sm text-muted">{children}</div>}
    </div>
  );
}
