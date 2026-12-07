import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { BackgroundTask } from "@/types/tasks";

export interface RetryDownloadHistoryEntry_Request {
  id: number;
}
export interface RetryDownloadHistoryEntry_Response {
  result: string;
}

export const RetryDownloadHistoryEntry = async (
  id: number
): Promise<APIResponse<RetryDownloadHistoryEntry_Response>> => {
  log("INFO", "API - Download History", "Retry Entry", `Retrying history entry ${id}`);
  try {
    const req: RetryDownloadHistoryEntry_Request = { id };
    const response = await apiClient.post<APIResponse<RetryDownloadHistoryEntry_Response>>(
      `/download/history/retry`,
      req
    );
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error while retrying history entry");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Download History", "Retry Entry", `Failed to retry history entry ${id}`, { error });
    return ReturnErrorMessage<RetryDownloadHistoryEntry_Response>(error);
  }
};

// What Retry All did, the task's result
export interface RetryAllDownloadHistory_Result {
  jobs: number; // Download Queue jobs added, one for each item
  retried: number; // Failed downloads added back to the Download Queue
  already_queued: number; // Failed downloads whose item was already waiting in the Download Queue
  failed: number; // Failed downloads that couldn't be retried
}

// Adds every failed download back to the Download Queue as one background task, followed with the tasks stream
export const RetryAllDownloadHistory = async (): Promise<
  APIResponse<{ task: BackgroundTask<RetryAllDownloadHistory_Result> }>
> => {
  log("INFO", "API - Download History", "Retry All", "Retrying every failed download");
  try {
    const response =
      await apiClient.post<APIResponse<{ task: BackgroundTask<RetryAllDownloadHistory_Result> }>>(
        `/download/history/retry-all`
      );
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error while retrying the failed downloads");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Download History", "Retry All", "Failed to retry the failed downloads", { error });
    return ReturnErrorMessage<{ task: BackgroundTask<RetryAllDownloadHistory_Result> }>(error);
  }
};
