/**
 * The app's entry point (index.html loads it). It builds the long-lived
 * objects once (the API client, the React Query cache) and mounts <App />.
 * Providers that every screen needs (sign-in session, router, theme) go here.
 */
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { App } from "./App";
import { ApiProvider, createApiClient } from "./api/client";
// Tailwind (reset, theme tokens, utilities) and the self-hosted font.
import "./index.css";

const api = createApiClient();
// Server state lives in React Query: caching, retries and refetching.
const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 30_000, retry: 1 } },
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ApiProvider client={api}>
      <QueryClientProvider client={queryClient}>
        <App />
      </QueryClientProvider>
    </ApiProvider>
  </StrictMode>,
);
