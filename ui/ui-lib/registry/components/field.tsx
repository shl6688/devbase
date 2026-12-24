import type { ComponentProps } from "react";

import { cn } from "@/lib/utils";

export function FieldGroup({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("grid gap-4", className)} {...props} />;
}

export function Field({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("grid gap-2", className)} {...props} />;
}

export interface FieldLabelProps extends ComponentProps<"label"> {
  /** The id of the control this label is associated with. */
  readonly htmlFor: string;
}

export function FieldLabel({
  className,
  htmlFor,
  children,
  ...props
}: FieldLabelProps) {
  return (
    <label
      className={cn("text-sm font-medium leading-none", className)}
      htmlFor={htmlFor}
      {...props}
    >
      {children}
    </label>
  );
}

export function FieldDescription({
  className,
  ...props
}: ComponentProps<"p">) {
  return <p className={cn("text-sm leading-6 text-muted", className)} {...props} />;
}

export function FieldError({ className, ...props }: ComponentProps<"p">) {
  return (
    <p
      role="alert"
      className={cn("text-sm leading-5 text-danger", className)}
      {...props}
    />
  );
}
