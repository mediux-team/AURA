import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { MediuxCreatorInfo } from "@/types/mediux/mediux-creator-follow-hide";

export interface GetFollowedAndHiddenCreators_Response {
  creators: MediuxCreatorInfo[];
}

export const GetFollowedAndHiddenCreators = async (): Promise<APIResponse<GetFollowedAndHiddenCreators_Response>> => {
  log("INFO", "API - MediUX", "Fetch Followed and Hidden Creators", "Fetching the followed and hidden creators");
  try {
    const response =
      await apiClient.get<APIResponse<GetFollowedAndHiddenCreators_Response>>(`/mediux/creators/follow-hide`);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching the followed and hidden creators");
    } else {
      log(
        "INFO",
        "API - MediUX",
        "Fetch Followed and Hidden Creators",
        "Fetched the followed and hidden creators",
        response.data
      );
    }
    return response.data;
  } catch (error) {
    log(
      "ERROR",
      "API - MediUX",
      "Fetch Followed and Hidden Creators",
      `Failed to fetch the followed and hidden creators: ${error instanceof Error ? error.message : "Unknown error"}`,
      error
    );
    return ReturnErrorMessage<GetFollowedAndHiddenCreators_Response>(error);
  }
};
