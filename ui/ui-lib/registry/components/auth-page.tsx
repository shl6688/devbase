import type { ReactNode } from "react";

import { cn } from "@/lib/utils";

export interface AuthPageProps {
  /** The page's heading, rendered as its `h1`. */
  readonly title: ReactNode;
  readonly description?: ReactNode;
  readonly children: ReactNode;
  /** The application's mark, shown in a small tile. */
  readonly logo?: ReactNode;
  /** The application's name, beside the mark. */
  readonly name?: ReactNode;
  /** A short line at the bottom of the form column, such as terms or a copyright. */
  readonly footer?: ReactNode;
  /** Fills the right half from the `xl` breakpoint up. */
  readonly aside?: ReactNode;
  /** The accessible name of the `aside` landmark. */
  readonly asideLabel?: string;
  readonly className?: string;
}

/**
 * The frame around an authentication form: the form in a column on the left,
 * an optional brand or marketing panel on the right. Modeled on NocoBase's
 * AuthSplitLayout.
 */
export function AuthPage({
  aside,
  asideLabel,
  children,
  className,
  description,
  footer,
  logo,
  name,
  title,
}: AuthPageProps) {
  return (
    <div
      className={cn(
        "grid min-h-svh bg-background text-foreground",
        aside ? "xl:grid-cols-2" : undefined,
        className,
      )}
    >
      <div className="flex flex-col gap-6 p-6 md:p-10">
        <AuthBrand logo={logo} name={name} />
        <div className="flex flex-1 items-center justify-center">
          <div className="w-full max-w-sm">
            <header className="mb-8 grid gap-1.5">
              <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
              {description ? (
                <p className="text-sm text-balance text-muted">{description}</p>
              ) : null}
            </header>
            {children}
          </div>
        </div>
        {footer ? (
          <div className="text-center text-xs text-muted md:text-left [&_a]:underline [&_a]:underline-offset-4 [&_a:hover]:text-foreground">
            {footer}
          </div>
        ) : null}
      </div>
      {aside ? (
        <aside
          aria-label={asideLabel}
          className="relative isolate hidden overflow-hidden border-l border-border xl:block"
        >
          <DotPattern />
          {aside}
        </aside>
      ) : null}
    </div>
  );
}

interface AuthBrandProps {
  readonly logo?: ReactNode;
  readonly name?: ReactNode;
}

function AuthBrand({ logo, name }: AuthBrandProps) {
  if (!logo && !name) {
    return null;
  }

  return (
    <div className="flex items-center gap-2.5">
      {logo ? (
        <span className="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border bg-card p-1.5 shadow-sm [&_img]:size-full [&_img]:object-contain [&_svg]:size-5">
          {logo}
        </span>
      ) : null}
      {name ? (
        <span className="text-base font-semibold tracking-tight">{name}</span>
      ) : null}
    </div>
  );
}

function DotPattern() {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(color-mix(in_oklch,var(--foreground)_14%,transparent)_1px,transparent_1px)] [background-size:16px_16px] [mask-image:linear-gradient(to_bottom,black,transparent)]"
    />
  );
}
