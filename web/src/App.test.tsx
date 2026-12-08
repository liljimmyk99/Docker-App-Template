/**
 * An example component test: renders <App /> with a stubbed fetch (no API
 * needed) and checks what the user sees. Tests query by role and text, the
 * way a person or a screen reader finds things, not by class names.
 */
import { render, screen } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { App } from "./App";
import { ApiProvider, createApiClient } from "./api/client";

function renderApp(fetch: typeof globalThis.fetch) {
  const api = createApiClient({ baseUrl: "http://test", fetch });
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <ApiProvider client={api}>
      <QueryClientProvider client={qc}>
        <App />
      </QueryClientProvider>
    </ApiProvider>,
  );
}

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

test("shows the API's greeting", async () => {
  renderApp(async () => json(200, { message: "Hello, world!", server_time: "2026-01-02T03:04:05Z" }));
  expect(await screen.findByText("Hello, world!")).toBeInTheDocument();
});

test("shows the error message when the API refuses", async () => {
  renderApp(async () => json(400, { error: { code: "invalid_request", message: "Invalid name." } }));
  expect(await screen.findByText(/Invalid name\./)).toBeInTheDocument();
});
