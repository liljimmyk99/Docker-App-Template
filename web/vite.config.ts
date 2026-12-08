/**
 * Vite (dev server and production build) and Vitest (unit tests) config.
 *
 *   npm run dev    dev server on :5173 with hot reload; /v1 and /healthz proxy to the API
 *   npm run build  type-checks, then writes the static app to dist/ (web/Dockerfile serves it)
 *   npm test       Vitest in jsdom
 */
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  // The path the app is served under. "/" by default; a shared host that serves
  // several apps on one origin builds with e.g. BASE_PATH=/template-app/ (docker-compose.prod.yml).
  base: process.env.BASE_PATH || "/",
  plugins: [react(), tailwindcss()],
  resolve: {
    // `@/…` is `src/…` (shadcn/ui's import paths; also in tsconfig.json).
    alias: [{ find: /^@\//, replacement: fileURLToPath(new URL("./src/", import.meta.url)) }],
  },
  build: {
    // No source maps in the served build (docs/security.md).
    sourcemap: false,
    // Never inline fonts as data: URIs: the CSP allows fonts from 'self' only
    // (deploy/template-app.caddy). Other small assets keep Vite's default.
    assetsInlineLimit: (file) => (/\.(woff2?|ttf|otf)$/.test(file) ? false : undefined),
  },
  server: {
    // `npm run dev` proxies API calls to a locally running backend
    // (API_PROXY_TARGET overrides it; scripts/web.sh sets it from API_PORT).
    proxy: {
      "/v1": process.env.API_PROXY_TARGET ?? "http://localhost:8080",
      "/healthz": process.env.API_PROXY_TARGET ?? "http://localhost:8080",
    },
  },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    css: false,
  },
});
