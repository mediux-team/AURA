import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { Home } from "@/types/home";

export const GetHome = async (): Promise<APIResponse<Home>> => {
  try {
    log("INFO", "API - Home", "Fetch", "Fetching the Home page");
    const response = await apiClient.get<APIResponse<Home>>(`/home`);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching the Home page");
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Home", "Fetch", "Error fetching the Home page", { error });
    return ReturnErrorMessage<Home>(error);
  }
};
