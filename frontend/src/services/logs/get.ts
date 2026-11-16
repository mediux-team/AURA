import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse, LogData } from "@/types/api/api-response";

// The kinds of entry the Logs page can show on their own
export type LogKind = "" | "errors" | "warnings" | "requests" | "tasks";

// How many entries there are of each kind
export interface LogKindCounts {
  all: number;
  errors: number;
  warnings: number;
  requests: number;
  tasks: number;
}

export interface GetLogContents_Response {
  possible_actions_paths: Record<string, { label: string; section: string }>;
  log_entries: LogData[];
  total_log_entries: number;
  counts: LogKindCounts;
}

export const GetLogContents = async (
  filteredLogLevels: string[],
  filteredStatuses: string[],
  filteredActions: string[],
  itemsPerPage: number,
  pageNumber: number,
  search = "",
  kind: LogKind = "",
  hidePageLoads = false
): Promise<APIResponse<GetLogContents_Response>> => {
  log("INFO", "API - Logs", "Fetch Log Contents", "Fetching log contents");
  try {
    const params = {
      log_levels: filteredLogLevels.join(","),
      statuses: filteredStatuses.join(","),
      actions: filteredActions.join(","),
      search,
      kind,
      hide_page_loads: hidePageLoads,
      items_per_page: itemsPerPage,
      page_number: pageNumber,
    };
    const response = await apiClient.get<APIResponse<GetLogContents_Response>>(`/logs`, { params: params });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching log contents");
    } else {
      log("INFO", "API - Logs", "Fetch Log Contents", "Fetched log contents successfully", response.data);
    }
    return response.data;
  } catch (error) {
    log(
      "ERROR",
      "API - Logs",
      "Fetch Log Contents",
      `Failed to fetch log contents: ${error instanceof Error ? error.message : "Unknown error"}`,
      error
    );
    return ReturnErrorMessage<GetLogContents_Response>(error);
  }
};
