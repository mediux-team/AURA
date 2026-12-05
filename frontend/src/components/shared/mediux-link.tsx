import type { ReactNode } from "react";

import { cn } from "@/lib/cn";

// MediUX in a sentence, opening mediux.io. It looks like the text around it until hovered.
export function MediuxLink({ className, children = "MediUX" }: { className?: string; children?: ReactNode }) {
  return (
    <a
      href="https://mediux.io"
      target="_blank"
      rel="noopener noreferrer"
      // Doesn't also click the row or card it's in
      onClick={(e) => e.stopPropagation()}
      className={cn("text-inherit transition-colors hover:text-primary", className)}
    >
      {children}
    </a>
  );
}
