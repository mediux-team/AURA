"use client";

import { RefreshCcw as RefreshIcon } from "lucide-react";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";

import { floatingButtonClass } from "@/components/layout/floating-buttons";

import { cn } from "@/lib/cn";

interface RefreshButtonProps {
  onClick: () => void;
  refreshing?: boolean; // Clicks are ignored while refreshing
  className?: string;
}

// Shown on the right of Jump to Top. The icon spins while the page refreshes.
export function RefreshButton({ onClick, refreshing = false, className }: RefreshButtonProps) {
  const [container, setContainer] = useState<HTMLElement | null>(null);
  useEffect(() => setContainer(document.getElementById("floating-buttons")), []);
  if (!container) return null;

  return createPortal(
    <button
      type="button"
      className={cn(floatingButtonClass, "order-last", refreshing && "cursor-default opacity-70", className)}
      onClick={() => !refreshing && onClick()}
      aria-disabled={refreshing}
      aria-label={refreshing ? "Refreshing" : "Refresh"}
      title={refreshing ? "Refreshing" : "Refresh"}
    >
      <RefreshIcon className={cn(refreshing && "animate-spin")} />
      <span className="hidden sm:inline">{refreshing ? "Refreshing..." : "Refresh"}</span>
    </button>,
    container
  );
}
