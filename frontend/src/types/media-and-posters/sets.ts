import type { CollectionItem } from "@/app/collections/page";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";
import type {
  TYPE_DB_SET_TYPE_OPTIONS,
  TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS,
  TYPE_SET_TYPE_OPTIONS,
} from "@/types/ui-options";

export interface BaseMediuxItemInfo {
  tmdb_id: string;
  type: string;
  date_updated: string;
  status: string;
  title: string;
  tagline: string;
  release_date: string;
  tvdb_id: string;
  imdb_id: string;
  trakt_id: string;
  poster_url: string; // The item's own poster on MediUX
  backdrop_url: string; // The item's own backdrop on MediUX
  accent_color?: string; // MediUX's accent colour from the item's backdrop, as #rrggbb, empty when it has none
}

export interface BaseSetInfo {
  id: string;
  title: string;
  type: TYPE_SET_TYPE_OPTIONS;
  creator: string;
  date_created: string;
  date_updated: string;
  download_count: number; // How many times the set was downloaded on MediUX
}

// The set images are from, sent with collection images for the statistics
export type SetSummary = Pick<BaseSetInfo, "id" | "title" | "type" | "creator">;

export interface ImageFile {
  id: string;
  type: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS;
  modified: string;
  file_size: number;
  extension?: string; // File extension of the original, like jpg
  width?: number; // Size of the original in pixels, missing when unknown
  height?: number;
  original_url?: string; // The full quality image on MediUX, missing when its file type isn't known
  src: string;
  blurhash: string;
  language: string;
  item_tmdb_id: string;
  title?: string;
  season_number?: number;
  episode_number?: number;
}

export interface SetRef extends Omit<BaseSetInfo, "type"> {
  type: TYPE_DB_SET_TYPE_OPTIONS;
  images: ImageFile[];
  item_ids: string[];
  collection_id?: string; // For a collection set, its TMDB collection
  saved_collection_types?: string[]; // For a collection set, its collection images that are saved
  collection?: CollectionItem; // For a collection set, the media server collection its collection images apply to
  new_collection?: NewCollection; // For a collection set with no media server collection, the one aura can create
  collection_options?: CollectionItem[]; // For a collection set, every media server collection its collection images can apply to, best first
  collection_missing_movies?: Record<string, NewCollection["movies"]>; // For a collection set, the library's movies each of those collections doesn't have, by rating key, added on download
}

// A media server collection aura can create for a TMDB collection, with the library's movies from it
export interface NewCollection {
  tmdb_id: string; // The TMDB collection
  title: string;
  library_title: string;
  movies: { tmdb_id: string; rating_key: string; title: string; year: number }[];
}

export interface CollectionItemSetRef extends Omit<BaseSetInfo, "images"> {
  images: CollectionItemImageFile[];
  collection_id?: string; // The TMDB collection
  saved_collection_types?: string[]; // Its collection images that are saved
}

export interface CollectionItemImageFile extends Omit<ImageFile, "type"> {
  type: "collection_poster" | "collection_backdrop";
}

export interface BoxsetRef extends Omit<BaseSetInfo, "type"> {
  type: "boxset";
  set_ids: { [key: string]: string[] }; // IDs of sets (show, movie, collection) in this boxset
}

export interface IncludedItem {
  mediux_info: BaseMediuxItemInfo;
  media_item: MediaItem;
}

export interface PosterSetsResponse {
  sets: SetRef[];
  included_items: { [tmdb_id: string]: IncludedItem };
}
