import type { CollectionItem } from "@/app/collections/page";
import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { BackgroundTask } from "@/types/tasks";

// SavedCollectionImage is a collection's poster or backdrop, saved from a collection set
export interface SavedCollectionImage {
  id: number;
  library_title: string;
  collection_tmdb_id: string;
  collection_title: string;
  image_type: "collection_poster" | "collection_backdrop";
  set_id: string;
  set_title: string;
  set_creator: string;
  image_id: string;
  auto_download: boolean;
  last_downloaded: string;
  server_rating_key: string;
}

// SavedCollection is a saved collection, with its saved images
export interface SavedCollection {
  library_title: string;
  collection_tmdb_id: string;
  collection_title: string;
  auto_download: boolean;
  last_downloaded: string;
  images: SavedCollectionImage[];
  collection?: CollectionItem; // The collection on the media server, when it's found
}

// The collection a change is for
type SavedCollectionKey = Pick<SavedCollection, "library_title" | "collection_tmdb_id" | "collection_title">;

export const GetSavedCollections = async (): Promise<APIResponse<{ collections: SavedCollection[] }>> => {
  try {
    const response = await apiClient.get<APIResponse<{ collections: SavedCollection[] }>>(`/db/collections`);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error getting the saved collections");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - DB", "Saved Collections", "Failed to get the saved collections", error);
    return ReturnErrorMessage<{ collections: SavedCollection[] }>(error);
  }
};

// SetSavedCollectionAutoDownload turns Auto Download on or off for a saved collection
export const SetSavedCollectionAutoDownload = async (
  collection: SavedCollectionKey,
  autoDownload: boolean
): Promise<APIResponse<SavedCollectionKey>> => {
  try {
    const response = await apiClient.patch<APIResponse<SavedCollectionKey>>(`/db/collections`, {
      library_title: collection.library_title,
      collection_tmdb_id: collection.collection_tmdb_id,
      collection_title: collection.collection_title,
      auto_download: autoDownload,
    });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error changing the collection's Auto Download");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - DB", "Saved Collections", "Failed to change the collection's Auto Download", error);
    return ReturnErrorMessage<SavedCollectionKey>(error);
  }
};

// DeleteSavedCollection removes a saved collection, its images stay on the media server
export const DeleteSavedCollection = async (
  collection: SavedCollectionKey
): Promise<APIResponse<SavedCollectionKey>> => {
  try {
    const response = await apiClient.delete<APIResponse<SavedCollectionKey>>(`/db/collections`, {
      data: {
        library_title: collection.library_title,
        collection_tmdb_id: collection.collection_tmdb_id,
        collection_title: collection.collection_title,
      },
    });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error deleting the saved collection");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - DB", "Saved Collections", "Failed to delete the saved collection", error);
    return ReturnErrorMessage<SavedCollectionKey>(error);
  }
};

// The Saved Collections Bulk Edit actions the server runs, besides delete. update_overview sets the media server's
// description to the TMDB collection's overview from MediUX.
export type CollectionsBulkAction =
  "recheck" | "redownload" | "upgrade" | "auto_download_on" | "auto_download_off" | "update_overview";

// What a Saved Collections Bulk Edit action did
export interface CollectionsBulkResult {
  action: CollectionsBulkAction;
  done: number; // Collections the action was done for
  queued: number; // Download Queue jobs added
}

// BulkEditSavedCollections runs a Bulk Edit action on the saved collections as one background task
export const BulkEditSavedCollections = async (
  action: CollectionsBulkAction,
  collections: SavedCollectionKey[]
): Promise<APIResponse<{ task: BackgroundTask<CollectionsBulkResult> }>> => {
  try {
    const response = await apiClient.post<APIResponse<{ task: BackgroundTask<CollectionsBulkResult> }>>(
      `/db/collections/bulk`,
      {
        action,
        collections: collections.map((c) => ({
          library_title: c.library_title,
          collection_tmdb_id: c.collection_tmdb_id,
          collection_title: c.collection_title,
        })),
      }
    );
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error starting the Bulk Edit action");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - DB", "Saved Collections", "Failed to start the Bulk Edit action", error);
    return ReturnErrorMessage<{ task: BackgroundTask<CollectionsBulkResult> }>(error);
  }
};

// DeleteSavedCollections removes many saved collections at once, for Bulk Edit. Their images stay on the media server.
export const DeleteSavedCollections = async (
  collections: SavedCollectionKey[]
): Promise<APIResponse<{ collections: number; images: number }>> => {
  try {
    const response = await apiClient.post<APIResponse<{ collections: number; images: number }>>(
      `/db/collections/delete`,
      {
        collections: collections.map((c) => ({
          library_title: c.library_title,
          collection_tmdb_id: c.collection_tmdb_id,
          collection_title: c.collection_title,
        })),
      }
    );
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error deleting the saved collections");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - DB", "Saved Collections", "Failed to delete the saved collections", error);
    return ReturnErrorMessage<{ collections: number; images: number }>(error);
  }
};
