import type { CollectionItem } from "@/app/collections/page";
import type { LibraryItem } from "@/services/mediaserver/library-items";

import type { ImageFile } from "@/types/media-and-posters/sets";

// The numbers at the top of the Home page
export interface HomeStats {
  items: number; // Movies and shows on the main media server
  items_with_sets: number;
  saved_sets: number;
  saved_collections: number;
}

// One set the Auto Download check looked at for an item
export interface AutoDownloadSetResult {
  id: string;
  title: string;
  creator: string;
  result: string;
  reason: string;
}

// An item the last Auto Download check queued images for, or had a problem with
export interface AutoDownloadItem {
  item?: LibraryItem; // The item on the main media server, when it's found
  title: string;
  year: number;
  type: string;
  library_title: string;
  tmdb_id: string;
  rating_key: string;
  edition?: string;
  result: "success" | "warning" | "error";
  message: string;
  sets: AutoDownloadSetResult[] | null;
}

// How many saved items the last Auto Download check had each result
export interface AutoDownloadCheck {
  started_at: string;
  finished_at: string;
  checked: number;
  queued: number; // Items with images added to the Download Queue
  skipped: number; // Items with nothing to download
  warnings: number;
  errors: number;
}

// The Auto Download job, its last check, and what it downloaded since
export interface HomeAutoDownload {
  enabled: boolean;
  running: boolean;
  next_run?: string;
  error?: string;
  last_check?: AutoDownloadCheck; // Missing until it first runs
  items: AutoDownloadItem[] | null; // The last check's items that weren't skipped, errors first
  since: string; // The downloads are from since, the last check or the last day
  sets: number;
  images: number;
  images_failed: number;
}

// One set downloaded, updated or applied again for an item
export interface HomeActivity {
  item?: LibraryItem; // The item on the main media server, when it's found
  collection?: CollectionItem; // The collection, for a collection's own images
  title: string;
  type: string;
  library_title: string;
  set_id: string;
  set_title: string;
  set_type: string;
  set_creator: string;
  source: string;
  kind: "download" | "update" | "reapply" | "saved";
  images: number;
  images_failed: number;
  created_at: string;
  group?: HomeActivityGroup; // A burst of downloads from one source, the row's numbers are its totals
}

// Many downloads from one source close together, like the images Collections to Create downloads
export interface HomeActivityGroup {
  count: number; // Downloads in it
  entries: HomeActivity[]; // The newest of them, newest first
}

// A set made or updated on MediUX lately, for an item on the main media server
// A collection set is shown for one of its movies
export interface HomeNewSet {
  item: LibraryItem; // Empty when the item isn't on the main media server
  in_library?: boolean; // The item, or one of a collection's movies, is on the main media server
  saved?: boolean; // The set is saved for the item
  item_tmdb_id?: string;
  item_title?: string; // The movie, show or collection the set is for, as MediUX names it
  item_year?: number;
  set_id: string;
  set_title: string;
  set_type: string; // movie, show or collection
  set_creator: string;
  new: boolean; // Made in the last days, not only updated
  favorite_rank: number; // From 1 for the best favorite creator, 0 when the creator isn't one
  download_count: number;
  updated_at: string;
  image?: ImageFile; // The set's poster, or another of its images
}

export interface HomeNewSets {
  days: number;
  sets: HomeNewSet[];
  total?: number; // The sets matching the query, on every page
  page?: number;
  per_page?: number;
  error?: string; // Why MediUX's feed couldn't be read
}

// Your items are the main media server's items without the set saved, everything is every set on MediUX
export type HomeNewSetsScope = "library" | "all";

export interface HomeNewSetsQuery {
  scope?: HomeNewSetsScope;
  type?: "" | "movie" | "show" | "collection";
  not_in_library?: boolean; // Only sets for items not on the main media server
  creator?: string; // Part of the creator's username
  newest_first?: boolean; // Newest first, without favorite creators first
  page?: number;
  per_page?: number;
}

// A movie or show added to the main media server lately, or a show with a new episode, that has MediUX sets but none saved
export interface HomeRecentItem {
  item: LibraryItem;
  added_at: number; // Unix seconds
  new_episode: boolean;
}

export interface Home {
  stats: HomeStats;
  auto_download: HomeAutoDownload;
  activity: HomeActivity[];
  recently_added: HomeRecentItem[];
}
