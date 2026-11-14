import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { DownloadQueuePage } from "@/types/database/download-queue";

export type GetAllDownloadQueueItems_Response = DownloadQueuePage;

// GetAllDownloadQueueItems gets one page of the Download Queue, of one source when it's set
export const GetAllDownloadQueueItems = async (
  limit: number,
  offset: number,
  source = ""
): Promise<APIResponse<GetAllDownloadQueueItems_Response>> => {
  try {
    log("INFO", "API - Download Queue", "Fetch", "Fetching download queue entries", { limit, offset, source });
    const response = await apiClient.get<APIResponse<GetAllDownloadQueueItems_Response>>(`/download/queue/item`, {
      params: { limit, offset, source },
    });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching download queue entries");
    } else {
      log("INFO", "API - Download Queue", "Fetch", "Fetched download queue entries successfully", {
        jobs: response.data.data?.jobs.length,
        total: response.data.data?.total,
      });
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Download Queue", "Fetch", "Error fetching download queue entries", { error });
    return ReturnErrorMessage<GetAllDownloadQueueItems_Response>(error);
  }
};
