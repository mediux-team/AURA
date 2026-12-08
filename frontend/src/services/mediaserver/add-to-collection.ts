import type { CollectionItem } from "@/app/collections/page";
import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";

export interface AddToCollection_Request {
  movie_tmdb_id: string; // A movie in the TMDB collection
  collection_rating_key: string;
  library_title: string;
}

export interface AddToCollection_Response {
  collection: CollectionItem;
  added: number; // How many movies were added
}

// AddToCollection adds the library's movies from a movie's TMDB collection that a collection doesn't have yet
export const AddToCollection = async (req: AddToCollection_Request): Promise<APIResponse<AddToCollection_Response>> => {
  log("INFO", "API - Media Server", "Add to Collection", `Adding to the collection ${req.collection_rating_key}`);
  try {
    const response = await apiClient.post<APIResponse<AddToCollection_Response>>(`/mediaserver/collections/add`, req);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error adding to the collection");
    }
    log("INFO", "API - Media Server", "Add to Collection", "Added to the collection", response.data);
    return response.data;
  } catch (error) {
    log("ERROR", "API - Media Server", "Add to Collection", "Failed to add to the collection", error);
    return ReturnErrorMessage<AddToCollection_Response>(error);
  }
};
