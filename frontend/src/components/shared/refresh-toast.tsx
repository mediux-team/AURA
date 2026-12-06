"use client";

import type { LibraryLoad, LibraryProgress } from "@/services/mediaserver/library-items";
import { CheckCircle2, Loader2, XCircle } from "lucide-react";
import { toast } from "sonner";

import { cn } from "@/lib/cn";

export interface RefreshToastState {
  status: "loading" | "success" | "error";
  title: string;
  percent?: number; // 0 to 100, or a busy bar without it while loading
  label?: string; // Shown in the bar
  shortLabel?: string; // Shown in the bar on narrow screens
  detail?: string; // Shown under the bar
}

// How long the toast stays up once the refresh is done
const DONE_DURATION_MS = 1500;
const ERROR_DURATION_MS = 3000;

// A refresh's toast. It's the same size at every step, only what's in it changes.
function RefreshToastCard({ state }: { state: RefreshToastState }) {
  const loading = state.status === "loading";
  const busy = loading && state.percent === undefined;
  const percent = loading ? Math.min(Math.max(state.percent ?? 0, 0), 100) : 100;

  return (
    <div
      className={cn(
        "w-full rounded-[1.25rem] border bg-background/95 px-4 py-3 text-foreground shadow-[0_10px_15px_-3px_rgb(0_0_0/0.25),0_4px_6px_-4px_rgb(0_0_0/0.25)] backdrop-blur-[8px]",
        // The border pulses while it runs, and is green or red once it's done
        loading && "animate-border-pulse",
        state.status === "success" && "border-green-500",
        state.status === "error" && "border-destructive"
      )}
    >
      {/* Titles are short enough for one line, a long creator name can take two */}
      <p className="flex min-w-0 items-start gap-2 text-sm leading-5 font-medium">
        <span className="flex h-5 shrink-0 items-center">
          {loading && <Loader2 className="h-4 w-4 animate-spin text-primary" />}
          {state.status === "success" && <CheckCircle2 className="h-4 w-4 text-green-500" />}
          {state.status === "error" && <XCircle className="h-4 w-4 text-destructive" />}
        </span>
        <span className="min-w-0 flex-1 line-clamp-2">{state.title}</span>
        {!busy && (
          <span className="shrink-0 text-xs leading-5 tabular-nums text-muted-foreground">{Math.round(percent)}%</span>
        )}
      </p>

      {/* The bar spans the toast, the percent is beside the title */}
      <div className="mt-2">
        <div className="relative h-4 w-full overflow-hidden rounded-md bg-primary/20">
          {busy ? (
            <div className="absolute inset-y-0 w-1/3 animate-refresh-progress rounded-md bg-primary" />
          ) : (
            <div
              className={cn(
                "h-full rounded-md transition-[width] duration-300",
                state.status === "loading" && "bg-primary",
                state.status === "success" && "bg-green-500",
                state.status === "error" && "bg-destructive"
              )}
              style={{ width: `${percent}%` }}
            />
          )}
          {loading && state.label && (
            <span className="pointer-events-none absolute inset-0 flex items-center justify-center px-2 text-[11px] leading-none text-white">
              <span className="hidden w-full min-w-0 truncate text-center sm:block">{state.label}</span>
              <span className="w-full min-w-0 truncate text-center sm:hidden">{state.shortLabel || state.label}</span>
            </span>
          )}
        </div>
      </div>

      {/* Always takes a line, so the toast doesn't change height */}
      <p className="mt-1.5 h-4 truncate text-xs text-muted-foreground">{state.detail ?? ""}</p>
    </div>
  );
}

// The refreshes still running, by toast
const running = new Set<string>();

// showRefreshToast shows a refresh's progress, or that it's done, in its toast
export function showRefreshToast(id: string, state: RefreshToastState) {
  if (state.status === "loading") running.add(id);
  else running.delete(id);
  toast.custom(() => <RefreshToastCard state={state} />, {
    id,
    unstyled: true,
    duration: state.status === "loading" ? Infinity : state.status === "error" ? ERROR_DURATION_MS : DONE_DURATION_MS,
  });
}

// dismissRefreshToast takes a refresh's toast away
export function dismissRefreshToast(id: string) {
  running.delete(id);
  toast.dismiss(id);
}

// refreshToastShowing reports whether a refresh's toast is still showing it running
export function refreshToastShowing(id: string) {
  return running.has(id);
}

// A library refresh's progress for its toast, by items. Each library counts the same until all sizes are known.
export function libraryProgressToast(progress: LibraryProgress): RefreshToastState {
  const libraries = progress.libraries;
  const loaded = (l: LibraryLoad) => (l.done ? l.total : Math.min(l.loaded, l.total));
  const totalItems = libraries.reduce((sum, l) => sum + l.total, 0);
  const sizesKnown = totalItems > 0 && libraries.every((l) => l.done || l.total > 0);
  const percent = sizesKnown
    ? (libraries.reduce((sum, l) => sum + loaded(l), 0) / totalItems) * 100
    : libraries.length > 0
      ? (libraries.reduce((sum, l) => sum + (l.done ? 1 : l.total > 0 ? loaded(l) / l.total : 0), 0) /
          libraries.length) *
        100
      : 0;
  const current = libraries.find((l) => !l.done);
  const done = libraries.filter((l) => l.done).length;
  return {
    status: "loading",
    title: "Loading libraries",
    percent,
    label: current
      ? current.total > 0
        ? `Loading ${current.title} · ${current.loaded.toLocaleString()} of ${current.total.toLocaleString()} items`
        : `Loading ${current.title}`
      : undefined,
    shortLabel: current
      ? current.total > 0
        ? `${current.title} · ${current.loaded.toLocaleString()}/${current.total.toLocaleString()}`
        : current.title
      : undefined,
    detail: `${done} of ${libraries.length} ${libraries.length === 1 ? "library" : "libraries"} loaded`,
  };
}
