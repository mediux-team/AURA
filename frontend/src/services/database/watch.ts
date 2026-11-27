import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";

export interface WatchItem_Response {
  watching: boolean;
  tmdb_id: string;
  library_title: string;
}

// WatchItemInDB notifies about the item's new sets on MediUX, or stops when watch is false
export const WatchItemInDB = async (
  tmdbID: string,
  libraryTitle: string,
  edition: string = "",
  watch: boolean = true
): Promise<APIResponse<WatchItem_Response>> => {
  const action = watch ? "Notify on New Sets" : "Stop Notifying on New Sets";
  log("INFO", "API - DB", action, `${action} for TMDB_ID: ${tmdbID} in library: ${libraryTitle}`);
  try {
    const response = await apiClient.patch<APIResponse<WatchItem_Response>>(
      watch ? `/db/watch` : `/db/watch/stop`,
      null,
      {
        params: { tmdb_id: tmdbID, library_title: libraryTitle, edition },
      }
    );
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || `Unknown error: ${action}`);
    }
    log("INFO", "API - DB", action, `${action} for TMDB_ID: ${tmdbID} done`, response.data);
    return response.data;
  } catch (error) {
    log("ERROR", "API - DB", action, `Failed: ${error instanceof Error ? error.message : "Unknown error"}`, error);
    return ReturnErrorMessage<WatchItem_Response>(error);
  }
};
