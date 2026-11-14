import type { DBSavedItem } from "@/types/database/db-poster-set";
import type { SelectedTypes } from "@/types/media-and-posters/media-item-and-library";

export type DownloadQueueJobStatus = "pending" | "processing" | "success" | "warning" | "error";

export interface DownloadQueueJob {
  id: number;
  tmdb_id: string;
  library_title: string;
  edition: string;
  media_item_title: string;
  item: DBSavedItem;
  status: DownloadQueueJobStatus;
  result_message: string;
  result_errors: string[];
  result_warnings: string[];
  created_at: string;
  started_at?: string;
  finished_at?: string;
}

// A job sent with a Download Queue event, without its item
export type DownloadQueueEventJob = Omit<DownloadQueueJob, "item"> & { source: string };

// One page of the Download Queue
export interface DownloadQueuePage {
  jobs: DownloadQueueJob[]; // The page's jobs, downloading first then in the order they download
  total: number; // The jobs of the chosen source
  all_total: number; // Every job in the queue
  processing: DownloadQueueJob[]; // The jobs downloading now, without their item
  next_job_id: number; // The job that downloads next, 0 when none is waiting
  sources: Record<string, number>; // How many jobs each source added
}

export type DownloadQueueEventType =
  | "snapshot"
  | "job_added"
  | "job_started"
  | "job_progress"
  | "job_finished"
  | "job_removed"
  | "queue_cleared"
  | "queue_reordered";

// An image of a job, and where it is
export interface DownloadQueueProgressImage {
  id: string;
  image_type: string;
  season_number?: number;
  episode_number?: number;
  status?: "waiting" | "downloading" | "done" | "failed";
}

export interface DownloadQueueProgress {
  job_id: number;
  media_item_title: string;
  active: DownloadQueueProgressImage[]; // Images being downloaded
  done: number; // Images of the job already downloaded
  failed: number; // Images of the job that couldn't be downloaded
  total: number; // Images the job downloads
  images?: DownloadQueueProgressImage[]; // Every image of the job, sent when it starts
  changed?: DownloadQueueProgressImage; // The image an update is for
}

export interface DownloadQueueEvent {
  type: DownloadQueueEventType;
  job?: DownloadQueueEventJob;
  job_ids?: number[]; // The jobs in the queue, for the snapshot
  progress?: DownloadQueueProgress;
}

export interface ImageDownloadResult {
  image_type: string;
  season_number?: number;
  episode_number?: number;
  success: boolean;
  failure_reason?: string;
}

export type DownloadHistoryStatus = "success" | "warning" | "error";

export interface DownloadHistoryEntry {
  id: number;
  tmdb_id: string;
  library_title: string;
  edition: string;
  media_item_title: string;
  media_item_year: number;
  set_id: string;
  set_title: string;
  set_creator: string;
  selected_types: SelectedTypes;
  warning_count: number;
  images_succeeded: number;
  images_failed: number;
  status: DownloadHistoryStatus;
  failed_images: ImageDownloadResult[];
  retry_count: number; // Times the set was retried, automatically or with Retry
  next_retry_at: string | null; // When it's retried automatically, null when it isn't
  created_at: string;
  rating_key?: string;
  media_item_type?: "movie" | "show"; // From its library, when the library is known
  source?: string; // What added the download that failed, empty for failures from before it was saved
}
