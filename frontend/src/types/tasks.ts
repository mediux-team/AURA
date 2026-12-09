// The kinds of background tasks
export type BackgroundTaskKind =
  | "main_media_server_switch"
  | "media_server_sync"
  | "saved_sets_bulk"
  | "saved_collections_bulk"
  | "refresh_metadata"
  | "silo_plugin_refresh"
  | "retry_all_failed"
  | "collection_suggestions"
  | "create_collections";

// A piece of work aura runs in the background, so it doesn't depend on a request staying open
export interface BackgroundTask<Result = unknown> {
  id: string;
  kind: BackgroundTaskKind;
  title: string; // What the task is doing, for the notifications
  running: boolean;
  step?: string; // The step the task is on, if it has steps
  current?: string; // The item being worked on
  done: number; // Items done
  total: number; // Items to do
  failed: number; // Items that couldn't be done
  errors: string[]; // The first few errors
  error?: string; // Why the task stopped before the end
  cancelled?: boolean; // Stopped because it was cancelled
  result?: Result; // What the task did, once it has finished
  started_at: string;
  finished_at?: string;
}

// A change to a task, or the tasks when the stream connects
export interface BackgroundTaskEvent {
  type: "snapshot" | "task";
  tasks?: BackgroundTask[];
  task?: BackgroundTask;
}
