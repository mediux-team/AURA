import type { CollectionItem } from "@/app/collections/page";
import { markOpenMediaItemSetSaved } from "@/helper/update-open-media-item";
import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { DBSavedItem } from "@/types/database/db-poster-set";

// A media item and the set chosen for it in the download window
export interface DownloadWindowEntry {
  item: DBSavedItem; // The media item with one set and its selected types
  add_to_db_only: boolean; // Saved without downloading
}

export interface DownloadWindowSubmit_Request {
  entries: DownloadWindowEntry[];
  auto_add_new_collection_items: boolean;
  collection_images?: DBSavedItem; // A collection's own images, applied to its media server collection
  create_collection?: { movie_tmdb_id: string; library_title: string; title: string }; // A collection to create first
}

// What happened to an entry
export interface DownloadWindowResult {
  job_id?: number; // The Download Queue job downloading the item
  saved_item?: DBSavedItem; // The item, once it's saved without downloading
  error?: string;
}

export interface DownloadWindowSubmit_Response {
  results: DownloadWindowResult[]; // In the same order as the entries
  collection?: DownloadWindowResult; // The collection images' job, or why the collection couldn't be created
  created_collection?: CollectionItem; // The collection created, or the one the library already had
  collection_created?: boolean; // Whether it was created, rather than already there
}

// Adds every item chosen in the download window to the Download Queue, or saves it without downloading, in one request.
// The queue gets each item's latest details when it runs, so they aren't got here first.
export const SubmitDownloadWindow = async (
  req: DownloadWindowSubmit_Request
): Promise<APIResponse<DownloadWindowSubmit_Response>> => {
  log("INFO", "API - Download Window", "Submit", `Submitting ${req.entries.length} items from the download window`);
  const now = new Date().toISOString();
  for (const entry of req.entries) {
    for (const set of entry.item.poster_sets) set.last_downloaded = now;
  }
  try {
    const response = await apiClient.post<APIResponse<DownloadWindowSubmit_Response>>(`/download/window`, req);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error submitting the download window");
    }

    // Show the sets as saved now. Queued sets are saved to the database when their job finishes.
    response.data.data?.results.forEach((result, i) => {
      if (result.error) return;
      const item = req.entries[i].item;
      for (const set of item.poster_sets) {
        markOpenMediaItemSetSaved({
          tmdbID: item.media_item.tmdb_id,
          libraryTitle: item.media_item.library_title,
          edition: item.media_item.edition,
          setID: set.id,
          setCreator: set.creator,
          selectedTypes: set.selected_types,
        });
      }
    });
    return response.data;
  } catch (error) {
    log(
      "ERROR",
      "API - Download Window",
      "Submit",
      `Failed to submit the download window: ${error instanceof Error ? error.message : "Unknown error"}`,
      error
    );
    return ReturnErrorMessage<DownloadWindowSubmit_Response>(error);
  }
};
