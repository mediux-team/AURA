import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { PosterSetsResponse } from "@/types/media-and-posters/sets";

// Sets loaded ahead for the items next to the Media Item page's, each used once within a minute
const PRELOAD_MAX_AGE_MS = 60_000;
const MAX_PRELOADED = 6;
const preloaded = new Map<string, { at: number; response: Promise<APIResponse<PosterSetsResponse>> }>();
const setsKey = (tmdbID: string, itemType: string, itemLibraryTitle: string, edition: string) =>
  [tmdbID, itemType, itemLibraryTitle, edition].join("\n");

// PreloadItemSets loads an item's sets in the background, for GetItemSets to use when the item is opened
export const PreloadItemSets = (tmdbID: string, itemType: string, itemLibraryTitle: string, edition: string = "") => {
  if (!tmdbID) return;
  const key = setsKey(tmdbID, itemType, itemLibraryTitle, edition);
  const kept = preloaded.get(key);
  if (kept && Date.now() - kept.at < PRELOAD_MAX_AGE_MS) return;
  preloaded.set(key, { at: Date.now(), response: fetchItemSets(tmdbID, itemType, itemLibraryTitle, edition, true) });
  // The oldest ones go first
  while (preloaded.size > MAX_PRELOADED) preloaded.delete(preloaded.keys().next().value!);
};

// ClearPreloadedItemSets forgets the preloaded sets, after a download changes what's saved
export const ClearPreloadedItemSets = () => preloaded.clear();

export const GetItemSets = async (
  tmdbID: string,
  itemType: string,
  itemLibraryTitle: string,
  edition: string = ""
): Promise<APIResponse<PosterSetsResponse>> => {
  const key = setsKey(tmdbID, itemType, itemLibraryTitle, edition);
  const kept = preloaded.get(key);
  preloaded.delete(key);
  if (kept && Date.now() - kept.at < PRELOAD_MAX_AGE_MS) {
    const response = await kept.response;
    if (response.status !== "error") {
      log("INFO", "API - MediUX", "Fetch Item Sets", `Used the preloaded sets for tmdbID: ${tmdbID}`);
      return response;
    }
  }
  return fetchItemSets(tmdbID, itemType, itemLibraryTitle, edition);
};

const fetchItemSets = async (
  tmdbID: string,
  itemType: string,
  itemLibraryTitle: string,
  edition: string,
  preload = false // A movie with no sets isn't an error then
): Promise<APIResponse<PosterSetsResponse>> => {
  log(
    "INFO",
    "API - MediUX",
    "Fetch Item Sets",
    `Fetching sets for tmdbID: ${tmdbID}, itemType: ${itemType}, itemLibraryTitle: ${itemLibraryTitle}`
  );
  try {
    const params = {
      tmdb_id: tmdbID,
      item_type: itemType,
      item_library_title: itemLibraryTitle,
      edition,
      ...(preload ? { preload: true } : {}),
    };

    const response = await apiClient.get<APIResponse<PosterSetsResponse>>(`/mediux/sets/item`, { params });
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || `Unknown error fetching sets for tmdbID: ${tmdbID}`);
    } else {
      log("INFO", "API - MediUX", "Fetch Item Sets", `Fetched sets for tmdbID: ${tmdbID} successfully`, response.data);
    }
    return response.data;
  } catch (error) {
    log(
      "ERROR",
      "API - MediUX",
      "Fetch Item Sets",
      `Failed to fetch sets for tmdbID: ${tmdbID}: ${error instanceof Error ? error.message : "Unknown error"}`,
      error
    );
    return ReturnErrorMessage<PosterSetsResponse>(error);
  }
};
