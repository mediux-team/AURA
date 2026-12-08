import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { ImageFile, NewCollection } from "@/types/media-and-posters/sets";
import type { BackgroundTask } from "@/types/tasks";

// A collection a library could have, for a TMDB collection with sets on MediUX
export interface CollectionSuggestion {
  tmdb_id: string; // The TMDB collection
  title: string;
  library_title: string;
  movies: NewCollection["movies"]; // The library's movies from it, the collection is created with them
  movie_count: number; // How many movies the TMDB collection has
  set_count: number; // How many sets MediUX has for it
  images?: CollectionSuggestionImages[]; // The images from your favorite creators, from the scan
  poster?: ImageFile; // The favorite creator's collection poster, for a preview
}

// The collection images a favorite creator's set has for a suggestion
export interface CollectionSuggestionImages {
  creator: string;
  set_id: string;
  set_title: string;
  types: string[]; // collection_poster, collection_backdrop
}

// The collections the last scan found that the libraries still don't have
export interface CollectionSuggestions {
  scanned_at?: string; // When the last scan finished, none before the first
  movies_checked: number;
  scan?: BackgroundTask; // The scan running now
  suggestions: CollectionSuggestion[];
}

const request = async <T>(what: string, send: () => Promise<{ data: APIResponse<T> }>): Promise<APIResponse<T>> => {
  try {
    const response = await send();
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || `Unknown error: ${what}`);
    }
    return response.data;
  } catch (error) {
    log("ERROR", "API - Media Server", "Collection Suggestions", `Failed: ${what}`, error);
    return ReturnErrorMessage<T>(error);
  }
};

// GetCollectionSuggestions gets the last scan's suggestions, and the scan running now
export const GetCollectionSuggestions = () =>
  request<CollectionSuggestions>("get the collection suggestions", () =>
    apiClient.get<APIResponse<CollectionSuggestions>>(`/mediaserver/collections/suggestions`)
  );

// ScanCollectionSuggestions starts a scan in the background, or returns the one running
export const ScanCollectionSuggestions = () =>
  request<{ task: BackgroundTask }>("scan for collection suggestions", () =>
    apiClient.post<APIResponse<{ task: BackgroundTask }>>(`/mediaserver/collections/suggestions/scan`)
  );

// CancelCollectionSuggestionsScan stops the running scan, the last scan's suggestions are kept
export const CancelCollectionSuggestionsScan = () =>
  request<{ task: BackgroundTask }>("cancel the collection suggestions scan", () =>
    apiClient.post<APIResponse<{ task: BackgroundTask }>>(`/mediaserver/collections/suggestions/scan/cancel`)
  );

// CreateSuggestedCollections creates the picked suggestions in the background. With downloadImages, each created
// collection's poster and backdrop from your favorite creators are added to the Download Queue.
export const CreateSuggestedCollections = (
  collections: { tmdb_id: string; library_title: string }[],
  downloadImages: boolean
) =>
  request<{ task: BackgroundTask }>("create the suggested collections", () =>
    apiClient.post<APIResponse<{ task: BackgroundTask }>>(`/mediaserver/collections/suggestions/create`, {
      collections,
      download_images: downloadImages,
    })
  );
