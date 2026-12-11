import { type ReactNode, useEffect, useRef } from "react";
import { usePageTitle } from "../lib/title";

/**
 * One task in the middle of the page, without the app shell: sign-in, account links.
 * When the title changes the step changed, so focus moves to it and it is read out.
 */
export function FocusedPage({ title, children }: { title: string; children: ReactNode }) {
  usePageTitle(title);
  const heading = useRef<HTMLHeadingElement>(null);
  const shown = useRef(title);
  useEffect(() => {
    if (shown.current === title) return;
    shown.current = title;
    heading.current?.focus();
  }, [title]);
  return (
    <main className="grid min-h-dvh place-items-center px-4 py-8">
      <div className="w-full max-w-sm rounded-xl border border-line bg-surface p-6 shadow-sm sm:p-8">
        <h1 ref={heading} tabIndex={-1} className="text-balance text-xl font-semibold tracking-tight outline-none">
          {title}
        </h1>
        {children}
      </div>
    </main>
  );
}
