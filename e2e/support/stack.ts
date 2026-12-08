/**
 * The pieces of the e2e stack (compose.yml) that tests and setup drive
 * directly. Add helpers here as the app grows: creating users with the API's
 * CLI (`compose("exec", "-T", "api", "/api", "user", "add", …)`), an API client
 * for arranging data, and so on (see Plate-Pusher's e2e/support/stack.ts).
 */
import { execFileSync } from "node:child_process";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";

/** The e2e stack's address; E2E_BASE_URL points the suite at another stack. */
export const BASE_URL = process.env.E2E_BASE_URL ?? "https://localhost:18443";
/** The same stack under a name that isn't `localhost`, which gets HSTS. */
export const HSTS_URL = "https://template-app.localhost:18443";

const E2E_DIR = dirname(dirname(fileURLToPath(import.meta.url)));

/** Runs `docker compose ...` for this stack (project template-app-e2e). */
export function compose(...args: string[]): string {
  return execFileSync("docker", ["compose", ...args], {
    cwd: E2E_DIR,
    encoding: "utf8",
    stdio: ["ignore", "pipe", "inherit"],
  });
}
