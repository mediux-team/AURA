import type { ImageFile } from "@/types/media-and-posters/sets";

// The URL of a MediUX image through aura, with its item and type for aura's cache log
export function mediuxImageURL(image: ImageFile, quality?: "thumb" | "optimized" | "original", libraryTitle?: string) {
  const params = new URLSearchParams({ asset_id: image.id, modified_date: image.modified });
  if (quality) params.set("quality", quality);
  if (image.type) params.set("type", image.type);
  if (image.item_tmdb_id) params.set("item_tmdb_id", image.item_tmdb_id);
  if (libraryTitle) params.set("library_title", libraryTitle);
  if (image.season_number !== undefined && image.season_number !== null)
    params.set("season_number", String(image.season_number));
  if (image.episode_number !== undefined && image.episode_number !== null)
    params.set("episode_number", String(image.episode_number));
  return `/api/images/mediux/item?${params.toString()}`;
}
