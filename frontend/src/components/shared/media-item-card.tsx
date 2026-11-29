"use client";

import type { CollectionItem } from "@/app/collections/page";
import { makePlural } from "@/helper/make_plural";
import { Bell, Check, EyeClosedIcon, EyeOffIcon } from "lucide-react";

import React from "react";

import Link from "next/link";

import { AssetImage } from "@/components/shared/asset-image";

import { cn } from "@/lib/cn";
import { useCollectionStore } from "@/lib/stores/global-store-collection-store";
import { useMediaStore } from "@/lib/stores/global-store-media-store";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

// The space between the cards in their grid, the titles need room under each poster
export const HOME_CARD_GRID_GAP = "gap-x-3 gap-y-5 sm:gap-x-4 sm:gap-y-6";

interface HomeMediaItemCardProps {
  item: MediaItem | CollectionItem;
  priority?: boolean; // Load the poster right away, for the cards at the top of the page
  saved?: boolean; // A collection with saved images
}

function isMediaItem(item: MediaItem | CollectionItem): item is MediaItem {
  return "db_saved_sets" in item;
}

// The item's state, shown on its poster
const savedBadge = {
  label: "Saved",
  className: "text-green-400",
  icon: <Check className="h-3.5 w-3.5" strokeWidth={3} />,
};

const statusBadge = (item: MediaItem | CollectionItem, saved: boolean) => {
  if (!isMediaItem(item)) return saved ? savedBadge : null;
  if (item.ignored_in_db && item.ignored_mode) {
    const always = item.ignored_mode === "always";
    return {
      label: always ? "Always ignored" : "Ignored for now",
      className: always
        ? "text-red-400"
        : item.ignored_mode === "until-set-available"
          ? "text-orange-400"
          : "text-yellow-400",
      icon: always ? <EyeOffIcon className="h-3.5 w-3.5" /> : <EyeClosedIcon className="h-3.5 w-3.5" />,
    };
  }
  if (item.db_saved_sets && item.db_saved_sets.length > 0) {
    return savedBadge;
  }
  return null;
};

const HomeMediaItemCard: React.FC<HomeMediaItemCardProps> = ({ item, priority = false, saved = false }) => {
  const { setMediaItem } = useMediaStore();
  const { setCollectionItem } = useCollectionStore();

  const mediaItem = isMediaItem(item) ? item : null;
  const status = statusBadge(item, saved);

  // The year or item count, the library and the edition, on one line
  const details = (
    mediaItem
      ? [mediaItem.year ? String(mediaItem.year) : "", item.library_title, mediaItem.edition]
      : [
          `${(item as CollectionItem).child_count} ${makePlural((item as CollectionItem).child_count, "movie")}`,
          item.library_title,
        ]
  ).filter(Boolean);

  return (
    <Link
      href={mediaItem ? "/media-item/" : "/collection-item/"}
      onClick={() => {
        if (mediaItem) setMediaItem(mediaItem);
        else setCollectionItem(item as CollectionItem);
      }}
      className="group flex min-w-0 flex-col gap-2 rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-[var(--primary-dynamic)] focus-visible:ring-offset-4 focus-visible:ring-offset-background"
    >
      {/* Poster */}
      <div className="relative overflow-hidden rounded-xl bg-secondary/40 shadow-md shadow-black/30 ring-1 ring-white/5 transition duration-300 group-hover:-translate-y-1 group-hover:shadow-xl group-hover:shadow-black/40 group-hover:ring-[var(--primary-dynamic)]/60">
        <AssetImage
          image={item}
          imageType={mediaItem ? "item" : "collection"}
          className="w-full"
          frame={false}
          priority={priority}
        />
        {(status || mediaItem?.watching_new_sets) && (
          <div className="absolute top-2 right-2 flex items-center gap-1">
            {/* Set to Notify on New Sets */}
            {mediaItem?.watching_new_sets && (
              <span
                title="Notifying on new sets"
                aria-label="Notifying on new sets"
                className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-black/70 text-sky-400 backdrop-blur-sm"
              >
                <Bell className="h-3.5 w-3.5" strokeWidth={2.5} />
              </span>
            )}
            {status && (
              <span
                className={cn(
                  "inline-flex h-6 items-center gap-1 rounded-full bg-black/70 px-2 text-xs font-semibold backdrop-blur-sm",
                  status.className
                )}
              >
                {status.icon}
                {status.label}
              </span>
            )}
          </div>
        )}
      </div>

      {/* Title and details */}
      <div className="flex min-w-0 flex-col gap-0.5 px-0.5">
        {/* One line on a phone, so every card's details line up */}
        <span
          title={item.title}
          className="truncate text-[13px] font-semibold leading-snug text-foreground transition-colors group-hover:text-[var(--primary-dynamic)] sm:line-clamp-2 sm:whitespace-normal sm:text-sm"
        >
          {item.title}
        </span>
        {details.length > 0 && <span className="truncate text-xs text-muted-foreground">{details.join(" · ")}</span>}
      </div>
    </Link>
  );
};

export default HomeMediaItemCard;
