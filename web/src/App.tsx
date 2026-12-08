/**
 * The template's only screen: proves the web app, the API client, the API and
 * the database are all connected by calling GET /v1/ping.
 * TODO(new-app): replace with the app shell (navigation, routes, sign-in gate).
 */
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useApi } from "./api/client";
import { Button } from "@/components/ui/button";

export function App() {
  const api = useApi();
  const [name, setName] = useState("world");

  // React Query caches by key; a new name is a new request.
  const ping = useQuery({
    queryKey: ["ping", name],
    queryFn: async () => {
      const { data, error } = await api.GET("/v1/ping", { params: { query: { name } } });
      if (error) throw new Error(error.error.message);
      return data;
    },
  });

  return (
    <main className="mx-auto flex min-h-dvh max-w-xl flex-col justify-center gap-6 p-6">
      <h1 className="text-3xl font-semibold tracking-tight">Template App</h1>
      <p className="text-muted-foreground">
        The web app, API and database are wired up. Start by editing <code>api/openapi.yaml</code>.
      </p>

      <section aria-labelledby="ping-heading" className="rounded-lg border bg-card p-4">
        <h2 id="ping-heading" className="mb-3 font-medium">
          API check
        </h2>
        <div className="flex gap-2">
          <label className="sr-only" htmlFor="name">
            Name
          </label>
          <input
            id="name"
            className="h-11 flex-1 rounded-md border border-input bg-background px-3"
            value={name}
            maxLength={64}
            onChange={(e) => setName(e.target.value || "world")}
          />
          <Button onClick={() => ping.refetch()}>Ping</Button>
        </div>
        <p role="status" className="mt-3 text-sm" data-testid="ping-result">
          {ping.isPending && "Calling the API…"}
          {ping.isError && `The API didn't answer: ${ping.error.message}`}
          {ping.data && ping.data.message}
        </p>
      </section>
    </main>
  );
}
