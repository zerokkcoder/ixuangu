import * as React from "react";
import { cn } from "../../lib/utils";

export function Input({ className, ...props }: React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      className={cn(
        "flex h-9 w-full rounded-md border border-black/20 bg-transparent px-3 py-1 text-sm outline-none focus:ring-2 focus:ring-black/10 dark:border-white/20",
        className,
      )}
      {...props}
    />
  );
}
