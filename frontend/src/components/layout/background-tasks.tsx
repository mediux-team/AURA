import { CancelCollectionSuggestionsScan } from "@/services/mediaserver/collection-suggestions";
import { subscribeToTasks } from "@/services/tasks";
import { toast } from "sonner";

import { useEffect } from "react";

import { useTasksStore } from "@/lib/stores/global-store-tasks";

import type { BackgroundTask } from "@/types/tasks";

// The kinds of tasks with no window of their own, so their progress shows in a notification
const PROGRESS_TOAST_KINDS: BackgroundTask["kind"][] = [
  "saved_sets_bulk",
  "saved_collections_bulk",
  "retry_all_failed",
  "create_collections",
];

// The kinds of tasks with a window that shows their progress, notified while it's closed
const WINDOW_PROGRESS_KINDS: BackgroundTask["kind"][] = ["collection_suggestions"];

// The kinds of tasks that can be cancelled from their notification
const CANCEL_TASK: Partial<Record<BackgroundTask["kind"], () => Promise<unknown>>> = {
  collection_suggestions: CancelCollectionSuggestionsScan,
};

// Keeps a progress toast one size, see globals.css
const PROGRESS_TOAST_CLASS = "progress-toast";

// The kinds of tasks that run after each download, so only an error is notified
const QUIET_KINDS: BackgroundTask["kind"][] = ["silo_plugin_refresh"];

// The second line of a progress toast, the count first so it always shows, like "4 of 12 · Dune Collection"
const progressText = (task: BackgroundTask) =>
  [task.total > 0 ? `${task.done.toLocaleString()} of ${task.total.toLocaleString()}` : "", task.current || task.step]
    .filter(Boolean)
    .join(" · ") || undefined;

// On phones the title is shorter, like "Checking movies: 2,666/3,169", and the second line is only the item
const progressTitle = (task: BackgroundTask) => {
  const count = task.total > 0 ? `: ${task.done.toLocaleString()}/${task.total.toLocaleString()}` : "";
  return (
    <>
      <span className="sm:hidden">{(task.step || task.title) + count}</span>
      <span className="hidden sm:inline">{task.title}</span>
    </>
  );
};
const progressDescription = (task: BackgroundTask) => {
  const text = progressText(task);
  if (!text) return undefined;
  return (
    <>
      {task.current && <span className="sm:hidden">{task.current}</span>}
      <span className="hidden sm:inline">{text}</span>
    </>
  );
};

// A window shows the task's progress
const shownInWindow = (task: BackgroundTask) => useTasksStore.getState().shownKinds[task.kind] === true;

// showProgressToast shows a running task's progress in a notification, with Cancel when it can be cancelled
export const showProgressToast = (task: BackgroundTask) => {
  const cancel = CANCEL_TASK[task.kind];
  toast.loading(progressTitle(task), {
    id: task.id,
    description: progressDescription(task),
    duration: Infinity,
    className: PROGRESS_TOAST_CLASS,
    action: cancel
      ? {
          label: "Cancel",
          onClick: (event) => {
            // Kept until the task says it's cancelled
            event.preventDefault();
            void cancel();
          },
        }
      : undefined,
  });
};

// The text of a finished task, the scan says what it found
const finishedText = (task: BackgroundTask): { title: string; description?: string } => {
  if (task.kind === "collection_suggestions") {
    const found = (task.result as { suggestions?: number } | undefined)?.suggestions ?? 0;
    return {
      title: found === 1 ? "Found 1 collection to create" : `Found ${found.toLocaleString()} collections to create`,
    };
  }
  if (task.kind === "saved_collections_bulk") return collectionsFinishedText(task);
  return { title: `${task.title} finished` };
};

// A Saved Collections Bulk Edit says what it did, and how many downloads it queued
const collectionsFinishedText = (task: BackgroundTask): { title: string; description?: string } => {
  const result = (task.result as { action?: string; done?: number; queued?: number } | undefined) ?? {};
  const done = result.done ?? 0;
  const queued = result.queued ?? 0;
  const collections = `${done} ${done === 1 ? "collection" : "collections"}`;
  const downloads = `${queued} ${queued === 1 ? "download" : "downloads"} added to the Download Queue`;
  switch (result.action) {
    case "recheck":
      return { title: `Rechecked ${collections}`, description: queued > 0 ? downloads : "No updated images" };
    case "redownload":
      return { title: `Redownloaded ${collections}`, description: downloads };
    case "upgrade":
      return {
        title: `Upgraded ${collections}`,
        description: queued > 0 ? downloads : "Already from your favorite creators",
      };
    case "auto_download_on":
      return { title: `Auto Download is on for ${collections}` };
    case "auto_download_off":
      return { title: `Auto Download is off for ${collections}` };
    case "update_overview":
      return { title: `Updated the overview of ${collections}` };
  }
  return { title: `${task.title} finished` };
};

// Tells you when a background task finishes, wherever you are in the app, and keeps the tasks store up to date
export function BackgroundTasks() {
  useEffect(() => {
    const { setTasks, setTask } = useTasksStore.getState();
    // Only tasks seen running are notified, not ones that finished before this page opened
    const seenRunning = new Set<string>();
    const notified = new Set<string>();

    const onTask = (task: BackgroundTask) => {
      setTask(task);
      if (task.running) {
        seenRunning.add(task.id);
        if (PROGRESS_TOAST_KINDS.includes(task.kind)) {
          showProgressToast(task);
        } else if (WINDOW_PROGRESS_KINDS.includes(task.kind)) {
          if (shownInWindow(task)) toast.dismiss(task.id);
          else showProgressToast(task);
        }
        return;
      }
      if (!seenRunning.has(task.id) || notified.has(task.id)) return;
      notified.add(task.id);

      // The progress toast's Cancel and one-line text go when it ends
      const options = {
        id: task.id,
        duration: 8000,
        description: undefined as string | undefined,
        action: undefined,
        className: undefined,
      };
      // The window shows how it ended
      if (WINDOW_PROGRESS_KINDS.includes(task.kind) && shownInWindow(task) && !task.error) {
        toast.dismiss(task.id);
        return;
      }
      if (task.cancelled) {
        toast.info(`${task.title} cancelled`, options);
      } else if (task.error) {
        toast.error(`${task.title} didn't finish`, { ...options, description: task.error });
      } else if (task.failed > 0) {
        toast.warning(`${task.title}: ${task.failed} couldn't be done`, {
          ...options,
          description: task.errors.slice(0, 3).join("\n"),
        });
      } else if (!QUIET_KINDS.includes(task.kind)) {
        const { title, description } = finishedText(task);
        toast.success(title, { ...options, description });
      }
    };

    // A task that finished while the page was hidden is notified when it shows again
    return subscribeToTasks((tasks) => {
      setTasks(tasks);
      for (const task of tasks) onTask(task);
    }, onTask);
  }, []);

  return null;
}
