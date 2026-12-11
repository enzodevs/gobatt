import { QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { isStatus } from "./lib/api";
import { shouldRetry } from "./lib/problem";
import { keys } from "./lib/session";
import { routeTree } from "./routeTree.gen";
import "./index.css";

const queryClient: QueryClient = new QueryClient({
  queryCache: new QueryCache({
    // A 401 on private data means the session ended: drop what it loaded and ask who is here.
    onError: (error, query) => {
      if (isStatus(error, 401) && query.queryKey[0] === keys.account[0]) {
        queryClient.removeQueries({ queryKey: keys.account });
        void queryClient.invalidateQueries({ queryKey: keys.me });
      }
    },
  }),
  defaultOptions: {
    // "always" makes a request fail at once when offline, so the page can say so; by default it would wait silently.
    queries: { networkMode: "always", refetchOnReconnect: true, retry: shouldRetry, refetchOnWindowFocus: false },
    mutations: { networkMode: "always" },
  },
});

// The route tree is generated from src/routes (pnpm routes): a file there is a route.
const router = createRouter({ routeTree, scrollRestoration: true });

// Registering the router types every Link, navigate and redirect: a path,
// param or search value no route accepts fails `pnpm typecheck`.
declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

const root = document.getElementById("root");
if (!root) throw new Error("index.html has no #root element");

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
