import { ChevronDown } from "lucide-react";
import type { SelectHTMLAttributes } from "react";

export function Select({ className = "", ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <span className={`relative inline-block ${className}`}>
      <select className="h-10 w-full appearance-none truncate rounded-xl border border-line bg-control pr-9 pl-4 text-ink disabled:opacity-50" {...props} />
      <ChevronDown size={16} aria-hidden="true" className="pointer-events-none absolute top-3 right-3 text-ink-muted" />
    </span>
  );
}
