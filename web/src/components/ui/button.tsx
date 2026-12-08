/**
 * shadcn/ui Button, copied into the repo and owned by us (web/AGENTS.md,
 * "Adding a component"). Add more with `npx shadcn@latest add <name>`.
 *
 * House rules applied here:
 * - 44px tall by default (the minimum touch target on a phone; shadcn's is
 *   36px). `sm` is for dense rows only; `icon` is a square icon button.
 * - An icon-only button must be named with `aria-label` (enforced by the types).
 * - Colours come from the theme tokens in src/index.css.
 */
import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md text-sm font-semibold whitespace-nowrap transition-all outline-none focus-visible:ring-[3px] focus-visible:ring-ring/35 disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/90",
        destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
        outline: "border border-input bg-card shadow-xs hover:bg-accent hover:text-accent-foreground",
        secondary: "bg-secondary text-secondary-foreground hover:bg-secondary/80",
        ghost: "hover:bg-accent hover:text-accent-foreground",
        link: "text-primary underline-offset-4 hover:underline",
      },
      size: {
        default: "h-11 px-4 has-[>svg]:px-3",
        sm: "h-9 gap-1.5 px-3 has-[>svg]:px-2.5",
        icon: "size-11",
      },
    },
    defaultVariants: { variant: "default", size: "default" },
  },
);

type ButtonSize = NonNullable<VariantProps<typeof buttonVariants>["size"]>;

/** An icon-only button has no text, so it must be named with `aria-label`. */
type SizeProps = { size?: Exclude<ButtonSize, "icon"> } | { size: "icon"; "aria-label": string };

type ButtonProps = Omit<React.ComponentProps<"button">, "aria-label"> & {
  "aria-label"?: string;
  variant?: VariantProps<typeof buttonVariants>["variant"];
  /** Render the child element (e.g. a link) with the button's styles instead of a <button>. */
  asChild?: boolean;
} & SizeProps;

function Button({ className, variant = "default", size = "default", asChild = false, ...props }: ButtonProps) {
  const Comp = asChild ? Slot.Root : "button";
  return (
    <Comp
      data-slot="button"
      data-variant={variant}
      data-size={size}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  );
}

export { Button, buttonVariants };
export type { ButtonProps };
