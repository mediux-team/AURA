"use client";

import type { AutodownloadResult } from "@/services/database/autodownload-force-check";
import { subscribeToDownloadQueue } from "@/services/downloads/queue-stream";
import { ChevronDown, ImageOff, RefreshCcw, X } from "lucide-react";

import { useEffect, useRef, useState } from "react";

import { AssetImage } from "@/components/shared/asset-image";
import { ChoiceChips } from "@/components/shared/filter-panel";
import { Button } from "@/components/ui/button";

import { cn } from "@/lib/cn";

import type { DBSavedItem } from "@/types/database/db-poster-set";

type RecheckStatus =
  | "failed"
  | "download_failed"
  | "warning"
  | "download_warning"
  | "queued"
  | "downloading"
  | "downloaded"
  | "skipped"
  | "no_changes";

// The statuses a Queued item moves through as its Download Queue job runs
type DownloadStatus = "downloading" | "downloaded" | "download_warning" | "download_failed" | "skipped";

// Failed first, then the ones that need a look
const STATUS_ORDER: RecheckStatus[] = [
  "failed",
  "download_failed",
  "warning",
  "download_warning",
  "downloading",
  "queued",
  "downloaded",
  "skipped",
  "no_changes",
];

const STATUS_LABELS: Record<RecheckStatus, string> = {
  failed: "Failed",
  download_failed: "Download Failed",
  warning: "Warning",
  download_warning: "Downloaded with Warnings",
  queued: "Queued",
  downloading: "Downloading",
  downloaded: "Downloaded",
  skipped: "Skipped",
  no_changes: "No Changes",
};

const STATUS_PILL: Record<RecheckStatus, string> = {
  failed: "bg-red-500/15 text-red-600 dark:text-red-400",
  download_failed: "bg-red-500/15 text-red-600 dark:text-red-400",
  warning: "bg-amber-500/15 text-amber-700 dark:text-amber-400",
  download_warning: "bg-amber-500/15 text-amber-700 dark:text-amber-400",
  queued: "bg-primary/15 text-primary",
  downloading: "bg-primary/15 text-primary animate-pulse",
  downloaded: "bg-green-500/15 text-green-700 dark:text-green-400",
  skipped: "bg-muted text-muted-foreground",
  no_changes: "bg-muted text-muted-foreground",
};

// The Download Queue source of a recheck's job
const RECHECK_SOURCE = "auto_download_recheck";

const SET_DOT: Record<string, string> = {
  error: "bg-red-500",
  warning: "bg-amber-500",
  success: "bg-green-500",
  skipped: "bg-muted-foreground/50",
};

// The item's status. Skipped with sets means every set was checked and nothing changed
const recheckStatus = (result: AutodownloadResult): RecheckStatus => {
  switch (result.overall_result) {
    case "error":
      return "failed";
    case "warning":
      return "warning";
    case "success":
      return "queued";
    default:
      return result.sets?.length ? "no_changes" : "skipped";
  }
};

// One line about the item, from its sets when they say more than the overall message
const recheckMessage = (result: AutodownloadResult, status: RecheckStatus): string => {
  const sets = result.sets ?? [];
  const reasons = (outcome: string) => sets.filter((set) => set.result === outcome).map((set) => set.reason);
  switch (status) {
    case "queued":
      // The first line, the images and why are in the sets
      return (
        reasons("success")
          .map((reason) => reason.split("\n")[0])
          .join(", ") || result.overall_message
      );
    case "failed":
      return reasons("error")[0] || result.overall_message;
    case "warning":
      return reasons("warning")[0] || result.overall_message;
    case "no_changes":
      return sets.every((set) => set.reason.startsWith("No changes"))
        ? "Everything is up to date"
        : sets[0]?.reason || result.overall_message;
    default:
      return result.overall_message;
  }
};

// The results of Force Autodownload Recheck on the Saved Items page
export function RecheckResults({
  results,
  findItem,
  onRecheck,
  onDismiss,
  onClear,
}: {
  results: Record<string, AutodownloadResult>;
  findItem: (title: string) => DBSavedItem | undefined;
  onRecheck: (title: string, item: DBSavedItem) => void;
  onDismiss: (title: string) => void;
  onClear: () => void;
}) {
  const [collapsed, setCollapsed] = useState(false);
  const [filter, setFilter] = useState<RecheckStatus | "">("");
  const [open, setOpen] = useState<Record<string, boolean>>({});
  // A Queued item's download, for the result it came from
  const [downloads, setDownloads] = useState<
    Record<string, { result: AutodownloadResult; status: DownloadStatus; message: string }>
  >({});

  // Follow the Queued items' jobs in the Download Queue
  const resultsRef = useRef(results);
  useEffect(() => {
    resultsRef.current = results;
  }, [results]);
  useEffect(() => {
    const update = (
      jobTitle: string | undefined,
      status: DownloadStatus,
      message: string,
      only: DownloadStatus[] | null = null
    ) => {
      setDownloads((prev) => {
        const next = { ...prev };
        for (const [title, result] of Object.entries(resultsRef.current)) {
          if (result.overall_result !== "success") continue;
          if (jobTitle !== undefined && jobTitle !== title && jobTitle !== result.item) continue;
          const current = prev[title]?.result === result ? prev[title].status : undefined;
          // Only a status in only is replaced, an item that hasn't moved from Queued always is
          if (only && current && !only.includes(current)) continue;
          next[title] = { result, status, message };
        }
        return next;
      });
    };
    // The recheck jobs downloading, with their image counts
    const jobs = new Map<number, { total: number; done: number; failed: number }>();
    const images = (n: number) => `${n} ${n === 1 ? "image" : "images"}`;
    return subscribeToDownloadQueue({
      onJobStarted: (job) => {
        if (job.source !== RECHECK_SOURCE) return;
        jobs.set(job.id, { total: 0, done: 0, failed: 0 });
        update(job.media_item_title, "downloading", "Downloading the images");
      },
      onJobProgress: (progress) => {
        if (!jobs.has(progress.job_id)) return;
        const { total, done, failed } = progress;
        jobs.set(progress.job_id, { total, done, failed });
        if (total > 0) {
          update(progress.media_item_title, "downloading", `Downloaded ${done + failed} of ${images(total)}`, [
            "downloading",
          ]);
        }
      },
      onJobFinished: (job) => {
        if (job.source !== RECHECK_SOURCE) return;
        const counts = jobs.get(job.id);
        jobs.delete(job.id);
        const failed = Math.max(counts?.failed ?? 0, job.result_errors?.length ?? 0);
        const downloaded = counts && counts.total > 0 ? `${images(counts.total - failed)} downloaded` : "";
        if (job.status === "error") {
          const summary = counts && counts.total > 0 ? `${failed} of ${images(counts.total)} failed to download` : "";
          update(
            job.media_item_title,
            "download_failed",
            [summary, job.result_errors?.[0]].filter(Boolean).join(". ") || "The download failed"
          );
        } else if (job.status === "warning") {
          update(
            job.media_item_title,
            "download_warning",
            [downloaded, job.result_warnings?.[0]].filter(Boolean).join(". ") || "Downloaded with warnings"
          );
        } else {
          update(job.media_item_title, "downloaded", downloaded || "The images were downloaded");
        }
      },
      onJobRemoved: (job) => {
        if (job.source === RECHECK_SOURCE && job.status === "pending") {
          update(job.media_item_title, "skipped", "Removed from the Download Queue", []);
        }
      },
    });
  }, []);

  const entries = Object.entries(results).map(([title, result]) => {
    const download = downloads[title]?.result === result ? downloads[title] : undefined;
    const status = download?.status ?? recheckStatus(result);
    return { title, result, status, message: download?.message ?? recheckMessage(result, status) };
  });
  if (entries.length === 0) return null;

  const counts = STATUS_ORDER.map((status) => ({
    status,
    count: entries.filter((entry) => entry.status === status).length,
  })).filter((c) => c.count > 0);
  // A filter with nothing left shows everything
  const activeFilter = counts.some((c) => c.status === filter) ? filter : "";
  const shown = entries
    .filter((entry) => activeFilter === "" || entry.status === activeFilter)
    .sort(
      (a, b) =>
        STATUS_ORDER.indexOf(a.status) - STATUS_ORDER.indexOf(b.status) || a.result.item.localeCompare(b.result.item)
    );

  return (
    <section className="mb-4 w-full rounded-xl ring-1 ring-inset ring-border/60" aria-label="Recheck Results">
      <div className="flex items-center gap-2 px-3 py-2.5 sm:px-4">
        <RefreshCcw className="h-4 w-4 shrink-0 text-primary" />
        <h3 className="text-sm font-medium">Recheck Results</h3>
        <span className="rounded-full bg-muted px-1.5 py-0.5 text-[11px] font-medium text-muted-foreground">
          {entries.length}
        </span>
        <div className="ml-auto flex items-center gap-1">
          <Button variant="outline" size="sm" className="h-8 cursor-pointer" onClick={onClear}>
            Clear
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8 cursor-pointer"
            onClick={() => setCollapsed(!collapsed)}
            aria-label={collapsed ? "Show the recheck results" : "Hide the recheck results"}
            aria-expanded={!collapsed}
          >
            <ChevronDown className={cn("h-4 w-4 transition-transform", !collapsed && "rotate-180")} />
          </Button>
        </div>
      </div>

      {!collapsed && (
        <>
          {counts.length > 1 && (
            <div className="px-3 pb-2.5 sm:px-4">
              <ChoiceChips
                options={counts.map((c) => ({ value: c.status, label: STATUS_LABELS[c.status], count: c.count }))}
                value={activeFilter}
                onChange={setFilter}
                anyLabel="All"
              />
            </div>
          )}
          <ul className="divide-y divide-border/50 border-t border-border/50">
            {shown.map(({ title, result, status, message }) => {
              const item = findItem(title);
              const isOpen = !!open[title];
              return (
                <li key={title}>
                  <div className="flex items-start gap-3 px-3 py-2 sm:px-4">
                    <button
                      type="button"
                      className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-left"
                      onClick={() => setOpen((prev) => ({ ...prev, [title]: !isOpen }))}
                      aria-expanded={isOpen}
                    >
                      <div className="w-8 shrink-0 overflow-hidden rounded">
                        {item ? (
                          <AssetImage image={item.media_item} imageType="item" aspect="poster" className="w-full" />
                        ) : (
                          <div className="flex aspect-[2/3] w-full items-center justify-center bg-muted text-muted-foreground">
                            <ImageOff className="h-3.5 w-3.5" />
                          </div>
                        )}
                      </div>
                      <div className="min-w-0 flex-1">
                        <p className={cn("text-sm font-medium", isOpen ? "break-words" : "line-clamp-2")}>
                          {result.item}
                        </p>
                        <p className={cn("text-xs text-muted-foreground", isOpen ? "break-words" : "line-clamp-2")}>
                          {message}
                        </p>
                      </div>
                    </button>
                    {/* The status, above the buttons */}
                    <div className="flex shrink-0 flex-col items-end gap-1">
                      <span className={cn("rounded-full px-2 py-0.5 text-[11px] font-medium", STATUS_PILL[status])}>
                        {STATUS_LABELS[status]}
                      </span>
                      <div className="flex items-center">
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 cursor-pointer text-muted-foreground hover:text-primary"
                          disabled={!item}
                          onClick={() => item && onRecheck(title, item)}
                          aria-label={`Recheck ${result.item}`}
                          title="Recheck"
                        >
                          <RefreshCcw className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 cursor-pointer text-muted-foreground hover:text-destructive"
                          onClick={() => onDismiss(title)}
                          aria-label={`Dismiss ${result.item}`}
                          title="Dismiss"
                        >
                          <X className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>

                  {/* Each set's result */}
                  {isOpen && result.sets?.length > 0 && (
                    <ul className="space-y-1.5 px-3 pb-3 sm:px-4">
                      {result.sets.map((set, index) => (
                        <li key={`${set.id}-${index}`} className="rounded-md bg-muted/40 px-2.5 py-2 text-xs">
                          <p className="flex items-start gap-2 break-words font-medium">
                            <span
                              className={cn(
                                "mt-1 h-1.5 w-1.5 shrink-0 rounded-full",
                                SET_DOT[set.result] ?? SET_DOT.skipped
                              )}
                            />
                            {set.title || `Set ${set.id}`}
                          </p>
                          <p className="mt-0.5 pl-3.5 text-muted-foreground">{set.creator}</p>
                          <p className="mt-0.5 whitespace-pre-line break-words pl-3.5">{set.reason}</p>
                        </li>
                      ))}
                    </ul>
                  )}
                </li>
              );
            })}
          </ul>
        </>
      )}
    </section>
  );
}
