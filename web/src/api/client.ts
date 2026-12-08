/**
 * The typed API client. `paths` comes from schema.gen.ts, which
 * openapi-typescript generates from api/openapi.yaml (`npm run gen:api`), so
 * every URL, parameter and response here is checked against the spec at
 * compile time. Never hand-write request or response types.
 *
 * Usage in a component:
 *   const api = useApi();
 *   const { data, error } = await api.GET("/v1/ping", { params: { query: { name } } });
 */
import { createContext, createElement, useContext, type ReactNode } from "react";
import createClient from "openapi-fetch";
import type { components, paths } from "./schema.gen";

export type ApiClient = ReturnType<typeof createApiClient>;

/** The standard error body every API route returns (`Error` in the spec). */
export type ErrorBody = components["schemas"]["Error"];

/**
 * Creates the client. The base URL defaults to this page's origin plus the
 * build's base path: the web container (or Vite in dev, or the proxy in
 * front) routes /v1 to the API, so the app never needs to know the API's host.
 * TODO(new-app): add the bearer token here once the app has sign-in
 * (Plate-Pusher's web/src/api/client.ts: authFetch and onSessionError).
 */
export function createApiClient(opts: { baseUrl?: string; fetch?: typeof fetch } = {}) {
  return createClient<paths>({
    baseUrl: opts.baseUrl ?? appOrigin(),
    // Resolve the global lazily so tests can stub it after the client is created.
    fetch: (req: Request) => (opts.fetch ?? globalThis.fetch)(req),
  });
}

/** The page's origin and the build's base path, without a trailing slash. */
function appOrigin(): string {
  return `${window.location.origin}${import.meta.env.BASE_URL}`.replace(/\/$/, "");
}

const ApiContext = createContext<ApiClient | null>(null);

/** Makes the client available to every component below it (see main.tsx). */
export function ApiProvider({ client, children }: { client: ApiClient; children: ReactNode }) {
  return createElement(ApiContext.Provider, { value: client }, children);
}

/** The API client from the nearest ApiProvider. */
export function useApi(): ApiClient {
  const api = useContext(ApiContext);
  if (!api) throw new Error("useApi must be used inside <ApiProvider>");
  return api;
}
