/** Runs once after the suite: removes the stack and its volumes, so every run starts from an empty database. */
import { compose } from "./stack.ts";

export default async function globalTeardown() {
  if (process.env.E2E_SKIP_STACK === "1" || process.env.E2E_KEEP_STACK === "1") return;
  compose("down", "-v");
}
