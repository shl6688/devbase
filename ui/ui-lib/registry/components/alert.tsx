import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "@/lib/utils";

export const alertVariants = cva(
  "relative grid w-full gap-1 rounded-lg border p-3 text-sm",
  {
    variants: {
      variant: {
        default: "border-border bg-card text-foreground",
        destructive: "border-danger/30 bg-danger/5 text-danger",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

export type AlertProps = ComponentProps<"div"> &
  VariantProps<typeof alertVariants>;

export function Alert({ className, variant, ...props }: AlertProps) {
  return (
    <div className={cn(alertVariants({ variant }), className)} {...props} />
  );
}

export function AlertTitle({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("font-medium", className)} {...props} />;
}

export function AlertDescription({
  className,
  ...props
}: ComponentProps<"div">) {
  return (
    <div
      className={cn("text-sm leading-6 [&_a]:underline", className)}
      {...props}
    />
  );
}
