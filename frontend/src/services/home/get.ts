import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { Home, HomeNewSets } from "@/types/home";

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
export const GetHomeNewSets = async (refresh = false): Promise<APIResponse<HomeNewSets>> => {
  try {
    log("INFO", "API - Dashboard", "Fetch", "Fetching New Sets for the Dashboard");
    const response = await apiClient.get<APIResponse<HomeNewSets>>(`/home/new-sets`, {
      params: refresh ? { refresh: true } : undefined,
    });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching New Sets");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Dashboard", "Fetch", "Error fetching New Sets", { error });
    return ReturnErrorMessage<HomeNewSets>(error);
  }
};
