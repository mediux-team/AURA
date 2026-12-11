import type { LibraryProgress } from "@/services/mediaserver/library-items";

import { log } from "@/lib/logger";
import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";

import type { LogStreamEvent } from "@/types/api/api-response";
import type { DownloadQueueEvent } from "@/types/database/download-queue";
import type { BackgroundTask, BackgroundTaskEvent } from "@/types/tasks";

// One stream has everything the app shows live, so a page uses one connection.
// Browsers allow only a few connections to a site, and streams left open by pages you left can use them all up.

interface AppEvents {
  queue: DownloadQueueEvent;
  tasks: BackgroundTaskEvent;
  library: LibraryProgress;
  logs: LogStreamEvent;
}
type Source = keyof AppEvents;
type Listener<S extends Source> = (event: AppEvents[S]) => void;

const listeners: { [S in Source]: Set<Listener<S>> } = {
  queue: new Set(),
  tasks: new Set(),
  library: new Set(),
  logs: new Set(),
};

// What the stream has sent so far, so a listener that joins later starts from the same place
const queueProgress = new Map<number, DownloadQueueEvent[]>(); // The progress events of each downloading job
const tasks = new Map<string, BackgroundTask>();
let library: LibraryProgress | null = null;

let es: EventSource | null = null;
let retry: ReturnType<typeof setTimeout> | undefined;
let pageEventsAdded = false;

const RETRY_DELAY_MS = 3000;

const remember = (source: Source, event: AppEvents[Source]) => {
  // A new log entry isn't kept, the Logs page loads again to show it
  if (source === "logs") return;
  if (source === "library") {
    library = event as LibraryProgress;
  } else if (source === "tasks") {
    const tasksEvent = event as BackgroundTaskEvent;
    if (tasksEvent.type === "snapshot") {
      tasks.clear();
      for (const task of tasksEvent.tasks ?? []) tasks.set(task.id, task);
    } else if (tasksEvent.task) {
      tasks.set(tasksEvent.task.id, tasksEvent.task);
    }
  } else {
    const queueEvent = event as DownloadQueueEvent;
    switch (queueEvent.type) {
      case "snapshot":
      case "queue_cleared":
        queueProgress.clear();
        break;
      case "job_progress":
        if (queueEvent.progress) {
          const jobID = queueEvent.progress.job_id;
          queueProgress.set(jobID, [...(queueProgress.get(jobID) ?? []), queueEvent]);
        }
        break;
      case "job_started":
      case "job_finished":
      case "job_removed":
        if (queueEvent.job) queueProgress.delete(queueEvent.job.id);
        break;
    }
  }
};

const dispatch = <S extends Source>(source: S, event: AppEvents[S]) => {
  for (const listener of listeners[source]) {
    try {
      listener(event);
    } catch (error) {
      log("ERROR", "API - Events", "Stream", `A ${source} listener failed`, { error });
    }
  }
};

const hasListeners = () => Object.values(listeners).some((set) => set.size > 0);
const pageVisible = () => typeof document === "undefined" || document.visibilityState === "visible";
// The stream isn't there until aura is set up
const setupNeeded = () => useOnboardingStore.getState().status?.needs_setup === true;

const connect = () => {
  clearTimeout(retry);
  if (es || !hasListeners() || !pageVisible() || setupNeeded()) return;
  es = new EventSource(`/api/events`, { withCredentials: true });
  es.onmessage = (message: MessageEvent<string>) => {
    try {
      const { source, event } = JSON.parse(message.data) as { source: Source; event: AppEvents[Source] };
      if (!(source in listeners)) return;
      remember(source, event);
      dispatch(source, event);
    } catch (error) {
      log("ERROR", "API - Events", "Stream", "Failed to read an event", { error });
    }
  };
  es.onerror = () => {
    log("WARN", "API - Events", "Stream", "The events stream disconnected, it will reconnect");
    // The browser stops trying after some errors, like when aura is restarting
    if (es?.readyState === EventSource.CLOSED) {
      es = null;
      retry = setTimeout(connect, RETRY_DELAY_MS);
    }
  };
};

const disconnect = () => {
  clearTimeout(retry);
  es?.close();
  es = null;
};

// The stream is closed while the page is hidden or left, so the browser doesn't keep it open,
// and opened again when you come back. The snapshots it sends then catch up on what was missed.
const onPageChange = () => {
  if (pageVisible()) connect();
  else disconnect();
};

const addPageEvents = () => {
  if (pageEventsAdded || typeof window === "undefined") return;
  pageEventsAdded = true;
  document.addEventListener("visibilitychange", onPageChange);
  window.addEventListener("pagehide", disconnect);
  window.addEventListener("pageshow", onPageChange);
  // Connects once setup is done
  useOnboardingStore.subscribe((state, previous) => {
    if (previous.status?.needs_setup && !state.status?.needs_setup) connect();
  });
};

// Listens to one source of the app's events. Returns a function that stops listening.
export const subscribeToAppEvents = <S extends Source>(source: S, listener: Listener<S>): (() => void) => {
  listeners[source].add(listener);
  addPageEvents();

  // Catch up with the stream, if it's already open
  if (source === "library" && library) {
    (listener as Listener<"library">)(library);
  } else if (source === "tasks" && es) {
    (listener as Listener<"tasks">)({ type: "snapshot", tasks: [...tasks.values()] });
  } else if (source === "queue") {
    // The queue's snapshot isn't repeated, a listener that joins only needs the downloads in progress
    for (const events of queueProgress.values()) {
      for (const event of events) (listener as Listener<"queue">)(event);
    }
  }

  connect();
  return () => {
    listeners[source].delete(listener);
    if (!hasListeners()) disconnect();
  };
};
