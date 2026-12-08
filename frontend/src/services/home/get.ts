import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { Home, HomeNewSets, HomeNewSetsQuery } from "@/types/home";

export const GetHome = async (): Promise<APIResponse<Home>> => {
  try {
    log("INFO", "API - Dashboard", "Fetch", "Fetching the Dashboard");
    const response = await apiClient.get<APIResponse<Home>>(`/home`);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching the Dashboard");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Dashboard", "Fetch", "Error fetching the Dashboard", { error });
    return ReturnErrorMessage<Home>(error);
  }
};

// New Sets is its own request, as it waits on MediUX. Refresh reads MediUX now instead of the kept copy.
export const GetHomeNewSets = async (
  refresh = false,
  query: HomeNewSetsQuery = {}
): Promise<APIResponse<HomeNewSets>> => {
  try {
    log("INFO", "API - Dashboard", "Fetch", "Fetching New Sets", { query });
    // Only the options that are set are sent
    const params = Object.fromEntries(
      Object.entries({ ...query, refresh: refresh || undefined }).filter(
        ([, value]) => value !== undefined && value !== "" && value !== false
      )
    );
    const response = await apiClient.get<APIResponse<HomeNewSets>>(`/home/new-sets`, { params });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching New Sets");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Dashboard", "Fetch", "Error fetching New Sets", { error });
    return ReturnErrorMessage<HomeNewSets>(error);
  }
};
