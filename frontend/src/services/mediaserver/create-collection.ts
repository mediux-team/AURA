import type { CollectionItem } from "@/app/collections/page";
import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";

export interface CreateCollection_Request {
  movie_tmdb_id: string; // A movie in the TMDB collection
  library_title: string;
  title: string;
}

export interface CreateCollection_Response {
  collection: CollectionItem;
  created: boolean; // Whether it was created, rather than already there
}

// CreateCollection creates the collection a movie is in on the main media server, or returns the one it has
export const CreateCollection = async (
  req: CreateCollection_Request
): Promise<APIResponse<CreateCollection_Response>> => {
  log(
    "INFO",
    "API - Media Server",
    "Create Collection",
    `Creating the collection '${req.title}' in ${req.library_title}`
  );
  try {
    const response = await apiClient.post<APIResponse<CreateCollection_Response>>(`/mediaserver/collections`, req);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error creating the collection");
    }
    log("INFO", "API - Media Server", "Create Collection", `Created the collection '${req.title}'`, response.data);
    return response.data;
  } catch (error) {
    log("ERROR", "API - Media Server", "Create Collection", "Failed to create the collection", error);
    return ReturnErrorMessage<CreateCollection_Response>(error);
  }
};
