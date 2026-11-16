import { subscribeToAppEvents } from "@/services/events";

import type { DownloadQueueEvent } from "@/types/database/download-queue";

export interface DownloadQueueStreamHandlers {
  onSnapshot: (jobIds: number[]) => void;
  onJobAdded: (job: NonNullable<DownloadQueueEvent["job"]>) => void;
  onJobStarted: (job: NonNullable<DownloadQueueEvent["job"]>) => void;
  onJobProgress: (progress: NonNullable<DownloadQueueEvent["progress"]>) => void;
  onJobFinished: (job: NonNullable<DownloadQueueEvent["job"]>) => void;
  onJobRemoved: (job: NonNullable<DownloadQueueEvent["job"]>) => void;
  onQueueCleared: () => void;
  onQueueReordered: () => void;
}

// Subscribes to live download queue updates. A snapshot comes when the app's events stream connects or reconnects,
// a listener that joins while it's open gets the progress of the jobs downloading.
export const subscribeToDownloadQueue = (handlers: Partial<DownloadQueueStreamHandlers>): (() => void) =>
  subscribeToAppEvents("queue", (evt) => {
    switch (evt.type) {
      case "snapshot":
        handlers.onSnapshot?.(evt.job_ids ?? []);
        break;
      case "job_added":
        if (evt.job) handlers.onJobAdded?.(evt.job);
        break;
      case "job_started":
        if (evt.job) handlers.onJobStarted?.(evt.job);
        break;
      case "job_progress":
        if (evt.progress) handlers.onJobProgress?.(evt.progress);
        break;
      case "job_finished":
        if (evt.job) handlers.onJobFinished?.(evt.job);
        break;
      case "job_removed":
        if (evt.job) handlers.onJobRemoved?.(evt.job);
        break;
      case "queue_cleared":
        handlers.onQueueCleared?.();
        break;
      case "queue_reordered":
        handlers.onQueueReordered?.();
        break;
    }
  });
