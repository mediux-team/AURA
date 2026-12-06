import { setRefsToFormItems } from "@/helper/download-modal/set-to-form-item";
import { formatLastUpdatedDate } from "@/helper/format-date-last-updates";
import { makePlural } from "@/helper/make_plural";
import { GetMediaItemDetails } from "@/services/mediaserver/get-media-item-details";
import type { CreatorBoxset } from "@/services/mediux/creator-sets";
import { ChevronDown, Download } from "lucide-react";

import { useEffect, useRef, useState } from "react";

import { AssetImage } from "@/components/shared/asset-image";
import DownloadModal from "@/components/shared/download-modal";
import { MediaCarousel } from "@/components/shared/media-carousel";
import { ShowFullSetsDisplay } from "@/components/shared/show-full-set";
import { Button } from "@/components/ui/button";

import { cn } from "@/lib/cn";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";
import type { ImageFile, IncludedItem, SetRef } from "@/types/media-and-posters/sets";

// How many posters a box set shows before it's opened
const BOXSET_STRIP_POSTERS = 8;
const BOXSET_STRIP_POSTERS_PHONE = 4;

export const RenderShowAndCollectionDisplay = ({
  set,
  includedItems,
  card = false,
  tile = false,
}: {
  set: SetRef;
  includedItems?: { [tmdb_id: string]: IncludedItem };
  card?: boolean; // Shown as a card
  tile?: boolean; // A card in a grid, its images above its details
}) => {
  // Find the first valid media item
  let initialMediaItem: MediaItem | undefined = undefined;
  let initialMediaKey: string | undefined = undefined;
  if (includedItems) {
    for (const itemId of set.item_ids) {
      const includedItem = includedItems[itemId];
      if (includedItem && includedItem.media_item.title && includedItem.media_item.rating_key) {
        initialMediaItem = includedItem.media_item;
        initialMediaKey = itemId;
        break;
      }
    }
  }

  // Local state for media item and includedItems
  const [mediaItem, setMediaItem] = useState<MediaItem | undefined>(initialMediaItem);
  const [localIncludedItems, setLocalIncludedItems] = useState(includedItems);

  const containerRef = useRef<HTMLDivElement | null>(null);
  const [isInView, setIsInView] = useState(false);
  const hasFetchedRef = useRef(false);

  // Keep localIncludedItems in sync with prop
  useEffect(() => {
    setLocalIncludedItems(includedItems);
  }, [includedItems]);

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const observer = new IntersectionObserver(
      ([entry]) => {
        setIsInView(entry.isIntersecting);
      },
      {
        root: null,
        // start fetch a bit before it appears
        rootMargin: "200px 0px",
        threshold: 0.1,
      }
    );

    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (!isInView) return;
    if (hasFetchedRef.current) return;

    if (
      mediaItem &&
      mediaItem.type === "show" &&
      !mediaItem.series &&
      initialMediaKey &&
      localIncludedItems &&
      localIncludedItems[initialMediaKey]
    ) {
      hasFetchedRef.current = true;
      let cancelled = false;

      GetMediaItemDetails(mediaItem.title, mediaItem.rating_key, mediaItem.library_title, "item")
        .then((details) => {
          if (!cancelled && details.data?.media_item?.series) {
            setMediaItem((prev) => (prev ? { ...prev, series: details?.data?.media_item?.series } : prev));
            setLocalIncludedItems((prev) => {
              if (!prev) return prev;
              return {
                ...prev,
                [initialMediaKey]: {
                  ...prev[initialMediaKey],
                  media_item: {
                    ...prev[initialMediaKey].media_item,
                    series: details.data?.media_item?.series,
                  },
                },
              };
            });
          }
        })
        .catch(() => {
          // allow retry if needed
          hasFetchedRef.current = false;
        });

      return () => {
        cancelled = true;
      };
    }
  }, [isInView, mediaItem, initialMediaKey, localIncludedItems]);

  // If set or includedItems change, reset mediaItem
  useEffect(() => {
    setMediaItem(initialMediaItem);
  }, [set, includedItems, initialMediaItem]);

  return (
    <div ref={containerRef} className={cn(card && "h-full")}>
      <MediaCarousel
        set={set}
        includedItems={localIncludedItems}
        mediaItem={mediaItem || ({} as MediaItem)}
        dimNotFound={true}
        card={card}
        tile={tile}
        showAddCollection
      />
    </div>
  );
};

export const RenderBoxsetDisplay = ({
  set,
  includedItems,
  hideSavedDefault = false,
  higherRankedCreators,
  hideHigherRankedDefault = false,
}: {
  set: CreatorBoxset;
  includedItems?: { [tmdb_id: string]: IncludedItem };
  hideSavedDefault?: boolean; // The download window opens with the items already saved hidden
  higherRankedCreators?: string[]; // The creators ranked above the box set's creator
  hideHigherRankedDefault?: boolean; // The download window opens with the items saved from them hidden
}) => {
  const [localIncludedItems, setLocalIncludedItems] = useState(includedItems);
  const [isOpen, setIsOpen] = useState(false);

  // Keep localIncludedItems in sync with prop
  useEffect(() => {
    setLocalIncludedItems(includedItems);
  }, [includedItems]);

  useEffect(() => {
    if (!isOpen || !localIncludedItems) return;

    // Collect only tmdb IDs that belong to this accordion's boxset
    const boxsetItemIds = new Set<string>();
    for (const posterSet of set.sets || []) {
      for (const itemId of posterSet.item_ids || []) {
        boxsetItemIds.add(itemId);
      }
    }

    // Only fetch show items in THIS accordion that are missing series
    const itemsToUpdate = Object.entries(localIncludedItems).filter(
      ([itemId, item]) =>
        boxsetItemIds.has(itemId) &&
        item.media_item &&
        item.media_item.type === "show" &&
        item.media_item.title &&
        item.media_item.rating_key &&
        !item.media_item.series
    );

    if (itemsToUpdate.length === 0) return;

    let cancelled = false;

    Promise.all(
      itemsToUpdate.map(async ([key, item]) => {
        try {
          const details = await GetMediaItemDetails(
            item.media_item.title,
            item.media_item.rating_key,
            item.media_item.library_title,
            "item"
          );
          return { key, series: details.data?.media_item?.series };
        } catch {
          return { key, series: undefined };
        }
      })
    ).then((results) => {
      if (cancelled) return;
      setLocalIncludedItems((prev) => {
        if (!prev) return prev;
        const updated = { ...prev };
        for (const { key, series } of results) {
          if (series) {
            updated[key] = {
              ...updated[key],
              media_item: {
                ...updated[key].media_item,
                series,
              },
            };
          }
        }
        return updated;
      });
    });

    return () => {
      cancelled = true;
    };
  }, [isOpen, localIncludedItems, set.sets]);

  // A strip of the box set's posters, one for each item
  const posters: ImageFile[] = [];
  const seenItems = new Set<string>();
  for (const posterSet of set.sets || []) {
    for (const image of posterSet.images || []) {
      if (image.type !== "poster" || seenItems.has(image.item_tmdb_id)) continue;
      seenItems.add(image.item_tmdb_id);
      posters.push(image);
    }
  }
  const shownPosters = posters.slice(0, BOXSET_STRIP_POSTERS);
  const setCount = set.sets?.length ?? 0;
  const updated = formatLastUpdatedDate(set.date_updated, set.date_created);

  return (
    <div className="rounded-2xl border border-border bg-secondary/40 p-3 sm:p-5">
      <div className="flex flex-wrap items-start gap-3">
        <button
          type="button"
          aria-expanded={isOpen}
          className="flex min-w-0 flex-1 cursor-pointer flex-col gap-1.5 text-left"
          onClick={() => setIsOpen((open) => !open)}
        >
          <span className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Box Set</span>
          <span className="flex items-center gap-2 text-base font-semibold sm:text-lg">
            {set.title}
            <ChevronDown className={cn("h-4 w-4 shrink-0 transition-transform", isOpen && "rotate-180")} />
          </span>
          <span className="text-sm text-muted-foreground">
            {setCount} {makePlural(setCount, "set")} · Updated {updated.charAt(0).toLowerCase() + updated.slice(1)}
          </span>
        </button>
        <DownloadModal
          baseSetInfo={set}
          formItems={setRefsToFormItems(set.sets || [], localIncludedItems || {})}
          hideSavedDefault={hideSavedDefault}
          higherRankedCreators={higherRankedCreators}
          hideHigherRankedDefault={hideHigherRankedDefault}
          trigger={
            <Button className="h-9 gap-2 bg-[var(--primary-dynamic)] font-semibold text-primary-foreground hover:bg-[var(--primary-dynamic)]/90 cursor-pointer max-sm:w-full">
              <Download className="h-4 w-4" />
              Download
            </Button>
          }
        />
      </div>

      {/* The posters, until it's opened */}
      {!isOpen && shownPosters.length > 0 && (
        <button
          type="button"
          aria-label={`Show the sets in ${set.title}`}
          className="mt-4 grid w-full cursor-pointer grid-cols-4 gap-2 sm:grid-cols-8"
          onClick={() => setIsOpen(true)}
        >
          {shownPosters.map((poster, index) => (
            <div
              key={poster.id}
              className={cn(
                "relative overflow-hidden rounded-lg",
                index >= BOXSET_STRIP_POSTERS_PHONE && "max-sm:hidden"
              )}
            >
              <AssetImage image={poster} imageType="mediux" aspect="poster" frame={false} />
              {/* The last poster says how many more there are */}
              {index === shownPosters.length - 1 && posters.length > shownPosters.length && (
                <span className="absolute inset-0 flex items-center justify-center bg-black/60 text-sm font-semibold text-white max-sm:hidden">
                  +{posters.length - shownPosters.length}
                </span>
              )}
              {index === BOXSET_STRIP_POSTERS_PHONE - 1 && posters.length > BOXSET_STRIP_POSTERS_PHONE && (
                <span className="absolute inset-0 flex items-center justify-center bg-black/60 text-sm font-semibold text-white sm:hidden">
                  +{posters.length - BOXSET_STRIP_POSTERS_PHONE}
                </span>
              )}
            </div>
          ))}
        </button>
      )}

      {isOpen && (
        <div className="mt-4">
          <ShowFullSetsDisplay
            baseSetInfo={set}
            posterSets={set.sets || []}
            includedItems={localIncludedItems}
            dimNotFound={true}
          />
        </div>
      )}
    </div>
  );
};
