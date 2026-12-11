import { useMatches } from "@tanstack/react-router";

declare module "@tanstack/react-router" {
  interface StaticDataRouteOption {
    /** Renders outside the signed-in shell, for anyone. */
    public?: boolean;
  }
}

/** Whether the current page is public: its route sets `staticData: { public: true }`. */
export function useIsPublicRoute() {
  return useMatches({ select: (matches) => matches.some((m) => m.staticData.public === true) });
}
