"use client";

import { sourceLabel } from "@/helper/format-download-source";
import { GetDownloadHistory } from "@/services/downloads/history-get";
import { RemoveAllDownloadHistory } from "@/services/downloads/history-remove";
import { RetryAllDownloadHistory, type RetryAllDownloadHistory_Result } from "@/services/downloads/history-retry";
import { GetAllDownloadQueueItems } from "@/services/downloads/queue-get";
import { RemoveAllFromQueue } from "@/services/downloads/queue-remove";
import { subscribeToDownloadQueue } from "@/services/downloads/queue-stream";
import { RotateCcw } from "lucide-react";
import { toast } from "sonner";

import React, { useCallback, useEffect, useRef, useState } from "react";

import Link from "next/link";

import { CustomPagination } from "@/components/shared/custom-pagination";
import { ConfirmDestructiveDialogActionButton } from "@/components/shared/dialog-destructive-action";
import DownloadEntryCard from "@/components/shared/download-entry";
import { DownloadQueueProgressPanel } from "@/components/shared/download-queue-progress";
import { ErrorMessage } from "@/components/shared/error-message";
import { ITEM_CARD_GRID } from "@/components/shared/item-card";
import Loader from "@/components/shared/loader";
import { ResponsiveGrid } from "@/components/shared/responsive-grid";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

import { useFailedDownloadsStore } from "@/lib/stores/global-store-failed-downloads";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useTask, useTasksStore } from "@/lib/stores/global-store-tasks";
import { useDownloadQueuePageStore } from "@/lib/stores/page-store-download-queue";

import { extractInfoFromSearchQuery } from "@/hooks/search-query";
import { useFirstPageOnSearch } from "@/hooks/use-paged-load";

import type { APIResponse } from "@/types/api/api-response";
import type {
  DownloadHistoryEntry,
  DownloadQueueProgress,
  DownloadQueuePage as QueuePage,
} from "@/types/database/download-queue";
import type { BackgroundTask } from "@/types/tasks";
import { ITEMS_PER_PAGE_OPTIONS } from "@/types/ui-options";

// PerPageSelect picks how many cards each page shows
const PerPageSelect: React.FC<{ value: number; onChange: (value: number) => void }> = ({ value, onChange }) => (
  <Select value={String(value)} onValueChange={(v) => onChange(Number(v))}>
    <SelectTrigger size="sm" className="shrink-0 cursor-pointer" aria-label="Per page">
      <SelectValue />
      <span className="text-muted-foreground">per page</span>
    </SelectTrigger>
    <SelectContent>
      {ITEMS_PER_PAGE_OPTIONS.map((option) => (
        <SelectItem key={option} value={String(option)}>
          {option}
        </SelectItem>
      ))}
    </SelectContent>
  </Select>
);

// SourceSelect picks which source's jobs the queue shows
const SourceSelect: React.FC<{ value: string; sources: string[]; onChange: (value: string) => void }> = ({
  value,
  sources,
  onChange,
}) => (
  <Select value={value} onValueChange={onChange}>
    <SelectTrigger
      size="sm"
      className="min-w-0 flex-1 cursor-pointer justify-start sm:w-52 sm:flex-none [&>svg]:ml-auto"
      aria-label="Source"
    >
      <span className="text-muted-foreground">Source</span>
      <SelectValue />
    </SelectTrigger>
    <SelectContent>
      <SelectItem value="all">All</SelectItem>
      {sources.map((source) => (
        <SelectItem key={source} value={source}>
          {sourceLabel(source)}
        </SelectItem>
      ))}
    </SelectContent>
  </Select>
);

// withImageStatuses is the job's latest progress with every image, as an update only has the image that changed
const withImageStatuses = (previous: DownloadQueueProgress | undefined, update: DownloadQueueProgress) => {
  if (update.images) return update;
  const changed = update.changed;
  const images = (previous?.images ?? []).map((image) =>
    changed && image.id === changed.id && image.image_type === changed.image_type ? changed : image
  );
  return { ...update, images };
};

// withoutJob is the progress without the job's
const withoutJob = (progress: Record<number, DownloadQueueProgress>, jobId: number) => {
  if (!(jobId in progress)) return progress;
  const rest = { ...progress };
  delete rest[jobId];
  return rest;
};

// pageCount is the number of pages for the total, at least one
const pageCount = (total: number, perPage: number) => Math.max(1, Math.ceil(total / perPage));

// How long changes wait before the page loads again, so a burst of changes loads it once
const REFRESH_DELAY_MS = 500;

const DownloadQueuePage: React.FC = () => {
  // States - Queue, the page of it shown
  const [queue, setQueue] = useState<QueuePage | null>(null);
  const [progress, setProgress] = useState<Record<number, DownloadQueueProgress>>({}); // By job ID
  const [queueLoading, setQueueLoading] = useState(true);
  const [queueError, setQueueError] = useState<APIResponse<unknown> | null>(null);

  // States - History, the page of it shown
  const [historyEntries, setHistoryEntries] = useState<DownloadHistoryEntry[]>([]);
  const [historyTotal, setHistoryTotal] = useState(0); // The failed downloads matching the search
  const [historyAllTotal, setHistoryAllTotal] = useState(0);
  const [historyLoading, setHistoryLoading] = useState(true);
  const [historyError, setHistoryError] = useState<APIResponse<unknown> | null>(null);
  const [maxRetries, setMaxRetries] = useState(0);

  // States - Pages, each tab has its own
  const [tab, setTab] = useState<"queue" | "history">("queue");
  const [queuePage, setQueuePage] = useState(1);
  const [sourceFilter, setSourceFilter] = useState("all");
  const queuePerPage = useDownloadQueuePageStore((state) => state.queuePerPage);
  const setQueuePerPage = useDownloadQueuePageStore((state) => state.setQueuePerPage);
  const [historyPage, setHistoryPage] = useState(1);
  const historyPerPage = useDownloadQueuePageStore((state) => state.failedPerPage);
  const setHistoryPerPage = useDownloadQueuePageStore((state) => state.setFailedPerPage);

  const setFailedCount = useFailedDownloadsStore((state) => state.setFailedCount);

  // The navbar's Queue link, clicked on this page, clears the source filter and goes back to the first pages
  const filtersCleared = useDownloadQueuePageStore((state) => state.filtersCleared);
  useEffect(() => {
    if (filtersCleared === 0) return;
    setSourceFilter("all");
    setQueuePage(1);
    setHistoryPage(1);
  }, [filtersCleared]);

  // Both tabs show only what matches the search bar
  const searchQuery = useSearchQueryStore((state) => state.searchQuery);
  const search = extractInfoFromSearchQuery(searchQuery).searchTitle;
  useFirstPageOnSearch(search, setQueuePage);
  useFirstPageOnSearch(search, setHistoryPage);

  // Only the latest request updates the page, when pages are changed quickly
  const queueRequest = useRef(0);
  const historyRequest = useRef(0);

  // A quiet fetch updates the page without the loader, for changes while the page is open
  const fetchQueue = useCallback(
    async (quiet = false) => {
      const request = ++queueRequest.current;
      if (!quiet) setQueueLoading(true);
      const source = sourceFilter === "all" ? "" : sourceFilter;
      const response = await GetAllDownloadQueueItems(queuePerPage, (queuePage - 1) * queuePerPage, source, search);
      if (request !== queueRequest.current) return;
      if (response.status === "error") {
        setQueueError(response);
      } else {
        setQueue(response.data ?? null);
        setQueueError(null);
      }
      setQueueLoading(false);
    },
    [queuePage, queuePerPage, sourceFilter, search]
  );

  const fetchHistory = useCallback(
    async (quiet = false) => {
      const request = ++historyRequest.current;
      if (!quiet) setHistoryLoading(true);
      const response = await GetDownloadHistory(historyPerPage, (historyPage - 1) * historyPerPage, search);
      if (request !== historyRequest.current) return;
      if (response.status === "error") {
        setHistoryError(response);
      } else {
        setHistoryEntries(response.data?.entries || []);
        setHistoryTotal(response.data?.total ?? 0);
        setHistoryAllTotal(response.data?.all_total ?? 0);
        setMaxRetries(response.data?.max_retries ?? 0);
        setHistoryError(null);
        setFailedCount(response.data?.all_total ?? 0);
      }
      setHistoryLoading(false);
    },
    [historyPage, historyPerPage, search, setFailedCount]
  );

  // Each tab loads its page when it opens, and quietly when its page, per page or source changes
  const queueLoaded = useRef(false);
  useEffect(() => {
    void fetchQueue(queueLoaded.current);
    queueLoaded.current = true;
  }, [fetchQueue]);
  const historyLoaded = useRef(false);
  useEffect(() => {
    void fetchHistory(historyLoaded.current);
    historyLoaded.current = true;
  }, [fetchHistory]);

  // The stream's handlers use the latest fetches, without subscribing again
  const fetchQueueRef = useRef(fetchQueue);
  const fetchHistoryRef = useRef(fetchHistory);
  useEffect(() => {
    fetchQueueRef.current = fetchQueue;
    fetchHistoryRef.current = fetchHistory;
  }, [fetchQueue, fetchHistory]);

  // Changes come in bursts, like a Plex refresh adding many jobs, so each tab loads once after them
  const refreshTimers = useRef<Partial<Record<"queue" | "history", ReturnType<typeof setTimeout>>>>({});
  const scheduleRefresh = useCallback((tab: "queue" | "history") => {
    if (refreshTimers.current[tab]) return;
    refreshTimers.current[tab] = setTimeout(() => {
      refreshTimers.current[tab] = undefined;
      void (tab === "queue" ? fetchQueueRef.current(true) : fetchHistoryRef.current(true));
    }, REFRESH_DELAY_MS);
  }, []);
  useEffect(() => {
    const timers = refreshTimers.current;
    return () => Object.values(timers).forEach((timer) => clearTimeout(timer));
  }, []);

  // Live updates over SSE. The events have no jobs, the page is loaded again after them.
  useEffect(() => {
    const unsubscribe = subscribeToDownloadQueue({
      // The stream connected again, after the page was hidden or the connection dropped
      onSnapshot: () => {
        setProgress({});
        scheduleRefresh("queue");
        scheduleRefresh("history");
      },
      onJobAdded: (job) => {
        scheduleRefresh("queue");
        // A retried failure counts its retry
        if (job.source === "retry") scheduleRefresh("history");
      },
      onJobStarted: (job) => {
        setProgress((prev) => withoutJob(prev, job.id));
        scheduleRefresh("queue");
      },
      onJobProgress: (jobProgress) => {
        setProgress((prev) => ({
          ...prev,
          [jobProgress.job_id]: withImageStatuses(prev[jobProgress.job_id], jobProgress),
        }));
      },
      onJobFinished: (job) => {
        setProgress((prev) => withoutJob(prev, job.id));
        scheduleRefresh("queue");
        // A job finishing means a new failure may exist
        scheduleRefresh("history");
      },
      onJobRemoved: (job) => {
        setProgress((prev) => withoutJob(prev, job.id));
        scheduleRefresh("queue");
      },
      onQueueCleared: () => {
        setProgress({});
        scheduleRefresh("queue");
      },
      onQueueReordered: () => scheduleRefresh("queue"),
    });

    return unsubscribe;
  }, [scheduleRefresh]);

  const onClearQueue = async () => {
    const response = await RemoveAllFromQueue();
    if (response.status === "error") {
      toast.error(`Error clearing queue: ${response.error?.message || "Unknown error occurred."}`);
    } else {
      toast.success(response.data?.result || "Cleared the download queue.");
    }
  };

  // Retry All, followed until it finishes
  const [retryAllTaskID, setRetryAllTaskID] = useState<string | null>(null);
  const retryAllTask = useTask(retryAllTaskID) as BackgroundTask<RetryAllDownloadHistory_Result> | undefined;
  const retryingAll = retryAllTask?.running ?? false;
  useEffect(() => {
    if (!retryAllTask || retryAllTask.running) return;
    setRetryAllTaskID(null);
    fetchHistory(true);
  }, [retryAllTask, fetchHistory]);

  const onRetryAll = async () => {
    const response = await RetryAllDownloadHistory();
    if (response.status === "error" || !response.data) {
      toast.error(`Error retrying the failed downloads: ${response.error?.message || "Unknown error occurred."}`);
      return;
    }
    useTasksStore.getState().setTask(response.data.task);
    setRetryAllTaskID(response.data.task.id);
  };

  const onClearHistory = async () => {
    const response = await RemoveAllDownloadHistory();
    if (response.status === "error") {
      toast.error(`Error clearing history: ${response.error?.message || "Unknown error occurred."}`);
    } else {
      toast.success(response.data?.result || "Cleared the download history.");
    }
    await fetchHistory();
  };

  const jobs = queue?.jobs ?? [];
  const processingJobs = queue?.processing ?? [];
  const allTotal = queue?.all_total ?? 0;
  const waitingTotal = Math.max(allTotal - processingJobs.length, 0);

  // The sources of the jobs in the queue
  const sources = Object.keys(queue?.sources ?? {}).sort((a, b) => sourceLabel(a).localeCompare(sourceLabel(b)));
  // A source without jobs left shows them all
  useEffect(() => {
    if (queue && sourceFilter !== "all" && !queue.sources[sourceFilter]) setSourceFilter("all");
  }, [queue, sourceFilter]);

  const queueTotalPages = pageCount(queue?.total ?? 0, queuePerPage);
  const historyTotalPages = pageCount(historyTotal, historyPerPage);

  // A page that's gone, after jobs finish or entries are removed, shows the last page
  useEffect(() => {
    if (queuePage > queueTotalPages) setQueuePage(queueTotalPages);
  }, [queuePage, queueTotalPages]);
  useEffect(() => {
    if (historyPage > historyTotalPages) setHistoryPage(historyTotalPages);
  }, [historyPage, historyTotalPages]);

  return (
    <div className="w-full space-y-4 px-4 py-4 sm:px-10">
      {/* Header */}
      <div className="min-w-0">
        <h1 className="text-2xl font-semibold">Download Queue</h1>
        <p className="text-sm text-muted-foreground tabular-nums">
          {allTotal > 0
            ? `${processingJobs.length.toLocaleString()} downloading · ${waitingTotal.toLocaleString()} waiting`
            : "Sets you download wait here until their images are saved."}
        </p>
      </div>

      <Tabs value={tab} onValueChange={(value) => setTab(value as "queue" | "history")} className="w-full gap-3">
        <div className="flex w-full items-center gap-2">
          <TabsList>
            <TabsTrigger value="queue">Queue</TabsTrigger>
            <TabsTrigger value="history">Failed</TabsTrigger>
          </TabsList>
          {/* The open tab's cards per page */}
          {tab === "queue" && allTotal > 0 && (
            <div className="ml-auto">
              <PerPageSelect
                value={queuePerPage}
                onChange={(value) => {
                  setQueuePerPage(value);
                  setQueuePage(1);
                }}
              />
            </div>
          )}
          {tab === "history" && historyAllTotal > 0 && (
            <div className="ml-auto">
              <PerPageSelect
                value={historyPerPage}
                onChange={(value) => {
                  setHistoryPerPage(value);
                  setHistoryPage(1);
                }}
              />
            </div>
          )}
        </div>

        <TabsContent value="queue" className="w-full">
          {queueLoading ? (
            <Loader className="mt-10" message="Loading download queue entries..." />
          ) : queueError ? (
            <div className="flex flex-col items-center p-6 gap-4">
              <ErrorMessage error={queueError} />
            </div>
          ) : (
            <>
              <div className="mb-3 flex w-full items-center gap-2">
                {allTotal > 0 && (
                  <SourceSelect
                    value={sources.includes(sourceFilter) ? sourceFilter : "all"}
                    sources={sources}
                    onChange={(value) => {
                      setSourceFilter(value);
                      setQueuePage(1);
                    }}
                  />
                )}
                <ConfirmDestructiveDialogActionButton
                  variant="outline"
                  className="ml-auto h-8 shrink-0 cursor-pointer border-1 text-destructive shadow-none hover:text-red-500"
                  confirmText="Clear Queue"
                  title="Clear Download Queue?"
                  description="Are you sure you want to remove all items from the download queue? Items downloading now are stopped once the images already downloading finish. This action cannot be undone."
                  onConfirm={onClearQueue}
                  disabled={allTotal === 0}
                >
                  Clear<span className="hidden sm:inline"> Queue</span>
                </ConfirmDestructiveDialogActionButton>
              </div>

              {processingJobs.length > 0 && (
                <div className="grid w-full grid-cols-1 gap-3 mb-4 lg:grid-cols-2">
                  {processingJobs.map((job) => (
                    <DownloadQueueProgressPanel
                      key={job.id}
                      progress={progress[job.id] ?? null}
                      processingTitle={job.media_item_title}
                    />
                  ))}
                </div>
              )}

              {allTotal === 0 ? (
                <p className="text-gray-500">
                  No download queue entries found. Add some items to the queue to get started.
                </p>
              ) : (queue?.total ?? 0) === 0 ? (
                <p className="text-gray-500">No download queue entries matching '{search}'.</p>
              ) : (
                <>
                  <ResponsiveGrid size="regular" className={ITEM_CARD_GRID}>
                    {jobs.map((job) => (
                      <DownloadEntryCard
                        key={job.id}
                        mode="queue"
                        job={job}
                        fetchQueueEntries={() => fetchQueue(true)}
                        canMoveToTop={job.status === "pending" && job.id !== queue?.next_job_id}
                      />
                    ))}
                  </ResponsiveGrid>
                  <CustomPagination
                    currentPage={queuePage}
                    totalPages={queueTotalPages}
                    setCurrentPage={setQueuePage}
                    scrollToTop={true}
                    filterItemsLength={queue?.total ?? 0}
                    itemsPerPage={queuePerPage}
                  />
                </>
              )}
            </>
          )}
        </TabsContent>

        <TabsContent value="history" className="w-full">
          {historyLoading ? (
            <Loader className="mt-10" message="Loading failed downloads..." />
          ) : historyError ? (
            <div className="flex flex-col items-center p-6 gap-4">
              <ErrorMessage error={historyError} />
            </div>
          ) : (
            <>
              <div className="mb-3 flex w-full flex-wrap items-center justify-between gap-2">
                <p className="text-sm text-muted-foreground">
                  Successful downloads show on the{" "}
                  <Link href="/saved-items" className="text-primary hover:underline">
                    Saved Items
                  </Link>{" "}
                  page.
                </p>
                <div className="flex items-center gap-2 ml-auto">
                  <Button
                    variant="outline"
                    className="h-8 cursor-pointer border-1 text-green-500 shadow-none hover:text-green-400"
                    onClick={onRetryAll}
                    disabled={historyAllTotal === 0 || retryingAll}
                  >
                    <RotateCcw className={retryingAll ? "animate-spin [animation-direction:reverse]" : undefined} />
                    Retry All
                  </Button>
                  <ConfirmDestructiveDialogActionButton
                    variant="outline"
                    className="h-8 cursor-pointer border-1 text-destructive shadow-none hover:text-red-500"
                    confirmText="Clear Failed"
                    title="Clear Failed Downloads?"
                    description="Are you sure you want to remove all failed downloads from this list? This action cannot be undone."
                    onConfirm={onClearHistory}
                    disabled={historyAllTotal === 0}
                  >
                    Clear Failed
                  </ConfirmDestructiveDialogActionButton>
                </div>
              </div>

              {historyAllTotal === 0 ? (
                <p className="text-gray-500">No failed downloads.</p>
              ) : historyTotal === 0 ? (
                <p className="text-gray-500">No failed downloads matching '{search}'.</p>
              ) : (
                <>
                  <ResponsiveGrid size="regular" className={ITEM_CARD_GRID}>
                    {historyEntries.map((entry) => (
                      <DownloadEntryCard
                        key={entry.id}
                        mode="history"
                        entry={entry}
                        maxRetries={maxRetries}
                        fetchHistory={() => fetchHistory(true)}
                      />
                    ))}
                  </ResponsiveGrid>
                  <CustomPagination
                    currentPage={historyPage}
                    totalPages={historyTotalPages}
                    setCurrentPage={setHistoryPage}
                    scrollToTop={true}
                    filterItemsLength={historyTotal}
                    itemsPerPage={historyPerPage}
                  />
                </>
              )}
            </>
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
};

export default DownloadQueuePage;
