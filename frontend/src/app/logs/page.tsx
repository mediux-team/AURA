"use client";

import { formatHourHeading } from "@/helper/format-date-last-updates";
import { subscribeToAppEvents } from "@/services/events";
import { ClearLogFiles } from "@/services/logs/clear";
import { DownloadDebugBundle } from "@/services/logs/debug-bundle";
import { GetLogContents, type GetLogContents_Response, type LogKind, type LogKindCounts } from "@/services/logs/get";
import { ArrowUp, Bug, EllipsisVertical, Loader2, ScrollText, Trash2, XCircle } from "lucide-react";
import { toast } from "sonner";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { type ActionsPaths, LogEntryRow, logEntryKeys } from "@/components/logs/log-entry";
import { CustomPagination } from "@/components/shared/custom-pagination";
import { ConfirmDestructiveDialog } from "@/components/shared/dialog-destructive-action";
import { ErrorMessage } from "@/components/shared/error-message";
import { FilterLogs } from "@/components/shared/filter-logs";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

import { cn } from "@/lib/cn";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useLogsPageStore } from "@/lib/stores/page-store-logs";

import { extractInfoFromSearchQuery } from "@/hooks/search-query";
import { useFirstPageOnSearch } from "@/hooks/use-paged-load";

import type { APIResponse, LogData, WrittenLogEntry } from "@/types/api/api-response";

// The quick filters, with the count each shows
const KINDS: { kind: LogKind; label: string; count: keyof LogKindCounts }[] = [
  { kind: "", label: "All", count: "all" },
  { kind: "errors", label: "Errors", count: "errors" },
  { kind: "warnings", label: "Warnings", count: "warnings" },
  { kind: "requests", label: "Requests", count: "requests" },
  { kind: "tasks", label: "Background tasks", count: "tasks" },
];

const EMPTY_COUNTS: LogKindCounts = { all: 0, errors: 0, warnings: 0, requests: 0, tasks: 0 };

// How often the times like "5m ago" move on
const NOW_TICK_MS = 30_000;

// How long new entries wait before the list loads again, so a burst of them loads it once
const LIVE_DELAY_MS = 750;

// How long a new entry stays highlighted
const FRESH_MS = 2500;

// Whether a new entry shows with the kind and page loads chosen. The other filters are checked when the list loads.
const showsNewEntry = (entry: WrittenLogEntry, kind: LogKind, hidePageLoads: boolean) => {
  if (hidePageLoads && entry.page_load) return false;
  switch (kind) {
    case "errors":
      return entry.status === "error";
    case "warnings":
      return entry.status === "warn";
    case "requests":
      return !!entry.path;
    case "tasks":
      return !entry.path;
  }
  return true;
};

export default function LogsPage() {
  // States - Loading & Error
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<APIResponse<GetLogContents_Response> | null>(null);

  // States - Responses and Data
  const [logEntries, setLogEntries] = useState<LogData[]>([]);
  const [totalLogEntries, setTotalLogEntries] = useState(0);
  const [counts, setCounts] = useState<LogKindCounts>(EMPTY_COUNTS);
  const [possibleActionsPaths, setPossibleActionsPaths] = useState<ActionsPaths>({});

  // The entries opened, by their key, so they stay open when the list loads again
  const [openEntries, setOpenEntries] = useState<Set<string>>(new Set());

  // States - Filters & Pagination
  const {
    levelsFilter,
    setLevelsFilter,
    statusFilter,
    setStatusFilter,
    actionsFilter,
    setActionsFilter,
    kindFilter,
    setKindFilter,
    hidePageLoads,
    setHidePageLoads,
    currentPage,
    setCurrentPage,
    itemsPerPage,
    setItemsPerPage,
  } = useLogsPageStore();

  // Only the entries with what's in the search bar
  const searchQuery = useSearchQueryStore((state) => state.searchQuery);
  const search = extractInfoFromSearchQuery(searchQuery).searchTitle;
  useFirstPageOnSearch(search, setCurrentPage);

  // Only the latest request updates the page, when filters change quickly or the list loads again
  const request = useRef(0);

  // New entries that aren't shown yet, because the list is scrolled or on another page
  const [newEntries, setNewEntries] = useState(0);

  // The entries that just showed up, highlighted for a moment
  const shownKeys = useRef<Set<string>>(new Set());
  const [freshKeys, setFreshKeys] = useState<Set<string>>(new Set());

  // A quiet fetch updates the list without the loading rows, for when it loads again while open
  const fetchLogs = useCallback(
    async (quiet = false) => {
      const thisRequest = ++request.current;
      if (!quiet) setLoading(true);
      const response = await GetLogContents(
        levelsFilter,
        statusFilter,
        actionsFilter,
        itemsPerPage,
        currentPage,
        search,
        kindFilter,
        hidePageLoads
      );
      if (thisRequest !== request.current) return;
      if (response.status === "error") {
        setError(response);
        setLogEntries([]);
        setTotalLogEntries(0);
        setCounts(EMPTY_COUNTS);
      } else {
        const entries = response.data?.log_entries || [];
        const keys = new Set(logEntryKeys(entries));
        // Entries loaded live are highlighted, not the ones from changing the filters or page
        if (quiet) {
          const fresh = [...keys].filter((key) => !shownKeys.current.has(key));
          if (fresh.length > 0) {
            setFreshKeys(new Set(fresh));
            setTimeout(() => setFreshKeys(new Set()), FRESH_MS);
          }
        }
        shownKeys.current = keys;
        setLogEntries(entries);
        setNewEntries(0);
        setPossibleActionsPaths(response.data?.possible_actions_paths || {});
        setTotalLogEntries(response.data?.total_log_entries || 0);
        setCounts(response.data?.counts ?? EMPTY_COUNTS);
        setError(null);
      }
      setLoading(false);
    },
    [levelsFilter, statusFilter, actionsFilter, itemsPerPage, currentPage, search, kindFilter, hidePageLoads]
  );

  useEffect(() => {
    void fetchLogs();
  }, [fetchLogs]);

  // Live updates. On the first page and scrolled to the top, new entries show straight away.
  // Otherwise they're counted, so the list doesn't move while you read it.
  const fetchLogsRef = useRef(fetchLogs);
  useEffect(() => {
    fetchLogsRef.current = fetchLogs;
  }, [fetchLogs]);
  const liveTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    const unsubscribe = subscribeToAppEvents("logs", (event) => {
      if (event.type !== "entry" || !showsNewEntry(event.entry, kindFilter, hidePageLoads)) return;
      if (currentPage === 1 && window.scrollY < 120) {
        if (liveTimer.current) return;
        liveTimer.current = setTimeout(() => {
          liveTimer.current = undefined;
          void fetchLogsRef.current(true);
        }, LIVE_DELAY_MS);
      } else {
        setNewEntries((n) => n + 1);
      }
    });
    return () => {
      unsubscribe();
      clearTimeout(liveTimer.current);
      liveTimer.current = undefined;
    };
  }, [kindFilter, hidePageLoads, currentPage]);

  const showNewEntries = () => {
    setNewEntries(0);
    window.scrollTo({ top: 0, behavior: "smooth" });
    if (currentPage !== 1) setCurrentPage(1);
    else void fetchLogs(true);
  };

  // Every row's "5m ago" moves on together
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), NOW_TICK_MS);
    return () => clearInterval(timer);
  }, []);

  const toggleEntry = (key: string) =>
    setOpenEntries((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });

  // The entries in groups by the hour they're from, newest first
  const groups = useMemo(() => {
    const keys = logEntryKeys(logEntries);
    const byHour: { heading: string; entries: { entry: LogData; key: string }[] }[] = [];
    logEntries.forEach((entry, i) => {
      const heading = entry.timestamp ? formatHourHeading(entry.timestamp, new Date(now)) : "Unknown time";
      const last = byHour[byHour.length - 1];
      if (last?.heading === heading) last.entries.push({ entry, key: keys[i] });
      else byHour.push({ heading, entries: [{ entry, key: keys[i] }] });
    });
    return byHour;
  }, [logEntries, now]);

  const [confirmClear, setConfirmClear] = useState(false);
  const clearLogsFromToday = async () => {
    const response = await ClearLogFiles(true);
    if (response.status === "error") {
      toast.error(response.error?.message || "Failed to clear today's logs");
      return;
    }
    toast.success(response.data?.message || "Cleared today's logs");
    setCurrentPage(1);
    await fetchLogs(true);
  };

  const [creatingBundle, setCreatingBundle] = useState(false);
  const downloadDebugBundle = async () => {
    setCreatingBundle(true);
    const result = await DownloadDebugBundle();
    setCreatingBundle(false);
    if (!result.ok) {
      toast.error(`Failed to download the debug bundle: ${result.error}`);
      return;
    }
    toast.success("Debug bundle downloaded");
  };

  const hasFilters = levelsFilter.length > 0 || statusFilter.length > 0 || actionsFilter.length > 0 || !!kindFilter;
  const clearFilters = () => {
    setLevelsFilter([]);
    setStatusFilter([]);
    setActionsFilter([]);
    setKindFilter("");
    setCurrentPage(1);
  };

  const totalPages = Math.ceil(totalLogEntries / itemsPerPage);

  return (
    <div className="mx-auto w-full max-w-6xl space-y-4 px-4 py-4 sm:px-6">
      {/* Header */}
      <div className="flex items-end justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-2xl font-semibold">Logs</h1>
          <p className="text-sm text-muted-foreground">What aura has done, newest first.</p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <FilterLogs
            levelsFilter={levelsFilter}
            setLevelsFilter={setLevelsFilter}
            statusFilter={statusFilter}
            setStatusFilter={setStatusFilter}
            actionsOptions={possibleActionsPaths}
            actionsFilter={actionsFilter}
            setActionsFilter={setActionsFilter}
            setCurrentPage={setCurrentPage}
            itemsPerPage={itemsPerPage}
            setItemsPerPage={setItemsPerPage}
          />
          {/* Not modal, so the dialog it opens isn't blocked when the menu closes */}
          <DropdownMenu modal={false}>
            <DropdownMenuTrigger asChild>
              <Button variant="outline" size="icon" aria-label="More log actions">
                {creatingBundle ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <EllipsisVertical className="h-4 w-4" />
                )}
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-52">
              <DropdownMenuItem onSelect={downloadDebugBundle} disabled={creatingBundle}>
                <Bug className="h-4 w-4" />
                Download Debug Bundle
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onSelect={() => setConfirmClear(true)}
                className="text-destructive focus:text-destructive"
              >
                <Trash2 className="h-4 w-4" />
                Clear Today&apos;s Logs
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      {/* Quick filters, with how many of each */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap gap-1.5">
          {KINDS.map(({ kind, label, count }) => {
            const active = kindFilter === kind;
            const n = counts[count];
            return (
              <button
                key={label}
                type="button"
                aria-pressed={active}
                onClick={() => {
                  setKindFilter(kind);
                  setCurrentPage(1);
                }}
                className={cn(
                  "inline-flex h-8 items-center gap-1.5 rounded-full px-3 text-xs font-medium ring-1 ring-inset transition-colors",
                  active
                    ? "bg-primary/15 text-primary ring-primary/40"
                    : "text-muted-foreground ring-border hover:bg-muted/60 hover:text-foreground"
                )}
              >
                {label}
                <span
                  className={cn(
                    "rounded-full px-1.5 py-px text-[10px] tabular-nums",
                    kind === "errors" && n > 0
                      ? "bg-red-500/15 text-red-400"
                      : kind === "warnings" && n > 0
                        ? "bg-amber-500/15 text-amber-400"
                        : "bg-muted"
                  )}
                >
                  {n}
                </span>
              </button>
            );
          })}
        </div>
        <div className="flex items-center gap-2">
          <Switch
            id="hide-page-loads"
            checked={hidePageLoads}
            onCheckedChange={(checked) => {
              setHidePageLoads(checked);
              setCurrentPage(1);
            }}
          />
          <Label htmlFor="hide-page-loads" className="text-sm text-muted-foreground">
            Hide page loads
          </Label>
        </div>
      </div>

      {/* Entries */}
      {loading ? (
        <div className="space-y-1.5" aria-label="Loading logs">
          {Array.from({ length: 8 }, (_, i) => (
            <div key={i} className="flex items-center gap-3 rounded-xl border border-border/60 bg-card/40 px-3 py-3">
              <div className="h-4 w-4 animate-pulse rounded-full bg-muted" />
              <div
                className="h-3 flex-1 animate-pulse rounded bg-muted"
                style={{ maxWidth: `${30 + ((i * 17) % 40)}%` }}
              />
              <div className="ml-auto h-3 w-24 animate-pulse rounded bg-muted/70" />
            </div>
          ))}
        </div>
      ) : error ? (
        <ErrorMessage error={error} />
      ) : logEntries.length === 0 ? (
        <div className="flex flex-col items-center rounded-xl border border-dashed border-border/70 px-6 py-14 text-center">
          <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-muted">
            <ScrollText className="h-5 w-5 text-muted-foreground" />
          </div>
          <p className="text-sm font-medium">No log entries{search ? ` matching "${search}"` : ""}</p>
          <p className="mt-1 text-xs text-muted-foreground">
            {hasFilters
              ? "Try clearing the filters."
              : hidePageLoads
                ? "Page loads are hidden. Turn off Hide page loads to see them."
                : "Entries show here as aura does things."}
          </p>
          {hasFilters && (
            <Button variant="outline" size="sm" className="mt-4" onClick={clearFilters}>
              <XCircle className="h-4 w-4" />
              Clear All Filters
            </Button>
          )}
        </div>
      ) : (
        <>
          {/* New entries that aren't shown yet */}
          {newEntries > 0 && (
            <div className="sticky top-[calc(var(--navbar-height)+0.75rem)] z-20 flex justify-center">
              <button
                type="button"
                onClick={showNewEntries}
                className="inline-flex items-center gap-1.5 rounded-full bg-primary px-4 py-1.5 text-xs font-semibold text-primary-foreground shadow-lg shadow-black/30 transition-transform hover:scale-105"
              >
                <ArrowUp className="h-3.5 w-3.5" />
                {newEntries} new {newEntries === 1 ? "entry" : "entries"}
              </button>
            </div>
          )}

          <div className="space-y-4">
            {groups.map((group) => (
              <section key={group.heading}>
                {/* Stays under the navbar while its entries scroll past */}
                <h2 className="sticky top-(--navbar-height) z-10 -mx-1 mb-1.5 bg-background/90 px-1 py-1.5 text-xs font-semibold tracking-wide text-muted-foreground uppercase backdrop-blur">
                  {group.heading}
                </h2>
                <div className="space-y-1.5">
                  {group.entries.map(({ entry, key }) => {
                    return (
                      <LogEntryRow
                        key={key}
                        log={entry}
                        paths={possibleActionsPaths}
                        open={openEntries.has(key)}
                        onToggle={() => toggleEntry(key)}
                        now={now}
                        fresh={freshKeys.has(key)}
                      />
                    );
                  })}
                </div>
              </section>
            ))}
          </div>

          <CustomPagination
            currentPage={currentPage}
            totalPages={totalPages}
            setCurrentPage={setCurrentPage}
            scrollToTop={true}
            filterItemsLength={totalLogEntries}
            itemsPerPage={itemsPerPage}
          />
        </>
      )}

      <ConfirmDestructiveDialog
        open={confirmClear}
        onOpenChange={setConfirmClear}
        onConfirm={clearLogsFromToday}
        title="Clear Today's Logs?"
        description="This removes every log entry from today. It can't be undone."
        confirmText="Clear Today's Logs"
      />
    </div>
  );
}
