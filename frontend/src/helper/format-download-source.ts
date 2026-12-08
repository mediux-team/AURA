// Where downloads came from
const SOURCE_LABELS: Record<string, string> = {
  download_window: "Download Window",
  download_queue: "Download Window", // The old Add to Queue button
  favorite_creators_new_item: "Favorite Creators, New Item",
  favorite_creators_all_items: "Favorite Creators, All Items",
  favorite_creators_new_collection: "Favorite Creators, New Collection",
  auto_upgrade: "Upgrades",
  manual_upgrade: "Upgrade to Favorite Creators",
  silo_plugin: "Silo Plugin",
  auto_download: "Auto Download",
  updated_sets: "Updated Sets Job",
  auto_download_recheck: "Auto Download Recheck",
  sonarr_webhook: "Sonarr Webhook",
  plex_refresh: "Plex refresh",
  retry: "Retry",
  redownload: "Redownload",
  bulk_redownload: "Bulk Redownload",
  backfill: "Saved sets, before tracking",
};

export const sourceLabel = (source: string) => SOURCE_LABELS[source] ?? source;

// downloadSource is what added a Download Queue job, the Download Window when it doesn't say or was the old Add to Queue
export const downloadSource = (source?: string) =>
  !source || source === "download_queue" ? "download_window" : source;
