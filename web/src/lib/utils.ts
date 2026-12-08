/**
 * Shared helpers. `cn` is the one every shadcn/ui component imports
 * (components.json points its "utils" alias here).
 */
import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

/** Joins class names and lets later Tailwind classes override earlier ones. */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
