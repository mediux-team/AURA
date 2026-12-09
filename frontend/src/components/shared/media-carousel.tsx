import type { CollectionItem } from "@/app/collections/page";
import { setRefsToFormItems, sortFormItems } from "@/helper/download-modal/set-to-form-item";
import { formatLastUpdatedDate } from "@/helper/format-date-last-updates";
import { makePlural } from "@/helper/make_plural";
import { setPageHref } from "@/helper/set-page-href";
import { Check, Download, FolderPlus, User } from "lucide-react";

import { useState } from "react";

import Link from "next/link";
import { useRouter } from "next/navigation";

import { CarouselDisplay } from "@/components/shared/carousel-display";
import { CreateCollectionDialog } from "@/components/shared/create-collection-dialog";
import DownloadModal, { type FormItemDisplay } from "@/components/shared/download-modal";
import { FavoriteRankBadge } from "@/components/shared/favorite-rank-badge";
import { SetFileCounts } from "@/components/shared/set-file-counts";
import { formatNumber } from "@/components/statistics/format";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Carousel, CarouselContent } from "@/components/ui/carousel";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";

import { cn } from "@/lib/cn";
import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { usePosterSetsStore } from "@/lib/stores/global-store-poster-sets";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";
import type { CollectionItemImageFile, IncludedItem, SetRef } from "@/types/media-and-posters/sets";

type MediaCarouselProps = {
  set: SetRef;
  includedItems?: { [tmdb_id: string]: IncludedItem };
  mediaItem: MediaItem;
  onMediaItemChange?: (item: MediaItem) => void;
  dimNotFound?: boolean;
  otherLibraryMediaItems?: MediaItem[];
  card?: boolean; // Shown as a card, with a border when it's the saved set
  tile?: boolean; // A card in a grid, its images above its details. A full width card on a phone.
  showAddCollection?: boolean; // Shows Add Collection next to Download when the main media server doesn't have the set's collection
  showDownloadCount?: boolean; // Shows how many times the set was downloaded on MediUX
};

// isMovieSet reports whether a set is one movie's
export const isMovieSet = (set: SetRef) => set.type === "movie";

export function MediaCarousel({
  set: givenSet,
  includedItems,
  mediaItem,
  onMediaItemChange,
  dimNotFound,
  otherLibraryMediaItems,
  card = false,
  tile = false,
  showAddCollection = false,
  showDownloadCount = false,
}: MediaCarouselProps) {
  const router = useRouter();

  // The collection a download created, the set's collection images apply to it now
  const [createdCollection, setCreatedCollection] = useState<CollectionItem>();
  const set = createdCollection ? { ...givenSet, collection: createdCollection, new_collection: undefined } : givenSet;
  const [isCreateCollectionOpen, setIsCreateCollectionOpen] = useState(false);
  const addCollection = showAddCollection && set.new_collection && set.new_collection.movies.length > 0;

  const { setPosterSets, setIncludedItems, setSetBaseInfo } = usePosterSetsStore();
  const { setMediaItem } = useMediaStore();
  const setHref = setPageHref({
    id: set.id,
    type: set.type,
    libraryTitle: mediaItem.library_title,
    tmdbID: mediaItem.tmdb_id,
    edition: mediaItem.edition,
  });

  const goToSetPage = () => {
    setPosterSets([set]);
    setIncludedItems(includedItems || {});
    setSetBaseInfo({
      id: set.id,
      title: set.title,
      type: set.type,
      creator: set.creator,
      date_created: set.date_created,
      date_updated: set.date_updated,
      download_count: set.download_count,
    });
    setMediaItem(mediaItem);
    router.push(setHref);
  };

  const { setSearchQuery } = useSearchQueryStore();

  const baseFormItems = setRefsToFormItems([set], includedItems || {});

  // Silo uses one item for every library it is in, so images apply to all libraries at once.
  // Only show one entry, and list the libraries it will apply to instead.
  const mediaServerType = useOnboardingStore((state) => state.status?.current_setup?.media_server?.type);
  const sharesItemsAcrossLibraries = mediaServerType === "Silo";
  const sharedLibraryTitles = sharesItemsAcrossLibraries
    ? [
        mediaItem.library_title,
        ...(otherLibraryMediaItems ?? [])
          .filter((otherItem) => otherItem.rating_key === mediaItem.rating_key)
          .map((otherItem) => otherItem.library_title),
      ]
    : [];

  const crossLibraryFormItems: FormItemDisplay[] = (
    sharesItemsAcrossLibraries ? [] : (otherLibraryMediaItems ?? [])
  ).flatMap((otherItem) =>
    baseFormItems
      .filter((item) => item.MediaItem.tmdb_id === otherItem.tmdb_id)
      .map((item) => ({ MediaItem: otherItem, Set: { ...item.Set } }))
  );
  // The item the page is for first, then the same item in other libraries, then the rest newest first
  const downloadModalFormItems = sortFormItems([...baseFormItems, ...crossLibraryFormItems], mediaItem);

  // A collection set's own poster and backdrop, for the media server collection they apply to
  const collectionImages = set.images.filter(
    (img): img is CollectionItemImageFile => img.type === "collection_poster" || img.type === "collection_backdrop"
  );

  // This set is the one saved for the item
  const savedSets = mediaItem?.db_saved_sets ?? [];
  const isSavedSet = savedSets.some((dbSet) => dbSet.id === set.id);
  // The collection's own images saved from this set
  const savedCollectionTypes = set.saved_collection_types ?? [];
  const isSavedCollection = savedCollectionTypes.length > 0;
  const updated = formatLastUpdatedDate(set.date_updated, set.date_created);
  // How many times the set was downloaded on MediUX, on its own line under the image counts
  const downloadCountLine = showDownloadCount ? (
    <p className="text-sm text-muted-foreground">
      {formatNumber(set.download_count)} {makePlural(set.download_count, "download")}
    </p>
  ) : null;

  // A tile shows its images above its details
  const tileCard = card && tile;

  return (
    <Carousel
      opts={{
        align: "start",
        dragFree: true,
        slidesToScroll: "auto",
      }}
      className={cn(
        "w-full",
        card && "h-full rounded-2xl border bg-secondary/40 p-1.5 sm:p-5",
        card && (isSavedSet || isSavedCollection ? "border-[var(--primary-dynamic)]" : "border-border"),
        tileCard &&
          "sm:flex sm:flex-col-reverse sm:justify-end sm:gap-3 sm:p-3 sm:[&_[data-slot=carousel-content]>div]:mb-0 sm:[&_[data-slot=carousel-item]]:basis-full!"
      )}
    >
      <div
        className={cn(
          "mb-3 flex flex-wrap items-start gap-3",
          card && "max-sm:px-1.5 max-sm:pt-1.5",
          tileCard && "sm:mb-0 sm:min-w-0 sm:flex-1 sm:flex-col sm:flex-nowrap sm:gap-3"
        )}
      >
        <div
          className={cn("flex w-full min-w-0 flex-col gap-1.5 sm:w-auto sm:flex-1", tileCard && "sm:w-full sm:gap-1")}
        >
          {/* A collection set covers every movie in the collection */}
          {set.type === "collection" && (
            <span className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Collection</span>
          )}
          <div className="flex flex-wrap items-center gap-2">
            <Link
              href={setHref}
              className={cn(
                "text-base font-semibold hover:underline cursor-pointer sm:text-lg",
                tileCard && "sm:text-sm sm:leading-snug"
              )}
              onClick={(e) => {
                e.stopPropagation();
                goToSetPage();
              }}
            >
              {set.title}
            </Link>

            {/* The collection's images saved from this set */}
            {!isSavedSet && isSavedCollection && (
              <span
                className="inline-flex h-6 items-center gap-1 rounded-full bg-[var(--primary-dynamic)] px-2.5 text-xs font-bold text-primary-foreground"
                title={`The collection's ${savedCollectionTypes
                  .map((type) => (type === "collection_poster" ? "poster" : "backdrop"))
                  .join(" and ")} from this set ${savedCollectionTypes.length > 1 ? "are" : "is"} saved`}
              >
                <Check className="h-3 w-3" strokeWidth={3} />
                Saved
              </span>
            )}

            {/* The saved set, it lists every set saved for the item */}
            {isSavedSet && (
              <Popover modal={true}>
                <PopoverTrigger asChild>
                  <button
                    type="button"
                    className="inline-flex h-6 items-center gap-1 rounded-full bg-[var(--primary-dynamic)] px-2.5 text-xs font-bold text-primary-foreground cursor-pointer"
                  >
                    <Check className="h-3 w-3" strokeWidth={3} />
                    Saved
                  </button>
                </PopoverTrigger>
                <PopoverContent className="max-w-[400px] rounded-lg p-3 flex flex-col gap-2">
                  <span className="text-sm text-muted-foreground">You saved this item with these sets</span>
                  <ul className="flex flex-col gap-1.5">
                    {savedSets.map((dbSet) => (
                      <li key={dbSet.id}>
                        <Button
                          variant="outline"
                          size="sm"
                          className="w-full justify-start cursor-pointer"
                          aria-label={`View saved set ${dbSet.id} ${dbSet.creator ? `by ${dbSet.creator}` : ""}`}
                          onClick={(e) => {
                            e.stopPropagation();
                            setSearchQuery(
                              `${mediaItem.title} Y:${mediaItem.year}: ID:${mediaItem.tmdb_id}: L:${mediaItem.library_title}:`
                            );
                            router.push("/saved-items");
                          }}
                        >
                          Set {dbSet.id}
                          {dbSet.creator ? ` by ${dbSet.creator}` : ""}
                        </Button>
                      </li>
                    ))}
                  </ul>
                </PopoverContent>
              </Popover>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
            <Avatar className="h-5 w-5 rounded-full">
              <AvatarImage src={`/api/images/mediux/avatar?username=${set.creator}`} className="h-5 w-5" />
              <AvatarFallback>
                <User className="h-3.5 w-3.5" />
              </AvatarFallback>
            </Avatar>
            <Link
              href={`/creator/${set.creator}`}
              className="font-medium text-foreground/90 hover:underline cursor-pointer truncate"
            >
              {set.creator}
            </Link>
            <FavoriteRankBadge username={set.creator} />
            <span aria-hidden="true" className={cn(tileCard && "sm:hidden")}>
              ·
            </span>
            <span className={cn(tileCard && "sm:w-full")}>
              Updated {updated.charAt(0).toLowerCase() + updated.slice(1)}
            </span>
          </div>

          {mediaItem && mediaItem.rating_key && mediaItem.title ? (
            <SetFileCounts
              mediaItem={mediaItem}
              set={set}
              includedItems={includedItems || {}}
              belowCounts={downloadCountLine}
            />
          ) : (
            downloadCountLine
          )}
        </div>

        <div className={cn("flex w-full shrink-0 items-center gap-2 sm:w-auto", tileCard && "sm:mt-auto sm:w-full")}>
          <DownloadModal
            baseSetInfo={set}
            formItems={downloadModalFormItems}
            sharedLibraryTitles={sharedLibraryTitles}
            onDownloadComplete={onMediaItemChange}
            onCollectionCreated={setCreatedCollection}
            collectionImages={
              collectionImages.length === 0
                ? undefined
                : set.collection
                  ? {
                      collection: set.collection,
                      images: collectionImages,
                      newCollection: set.new_collection,
                      options: set.collection_options,
                      missingMovies: set.collection_missing_movies,
                    }
                  : set.new_collection
                    ? {
                        // The collection aura creates on download, it has no key yet
                        collection: {
                          rating_key: "",
                          index: "",
                          title: set.new_collection.title,
                          child_count: set.new_collection.movies.length,
                          media_items: [],
                          library_title: set.new_collection.library_title,
                        },
                        images: collectionImages,
                        newCollection: set.new_collection,
                        options: set.collection_options,
                        missingMovies: set.collection_missing_movies,
                      }
                    : undefined
            }
            trigger={
              <Button
                className={cn(
                  "h-9 flex-1 gap-2 bg-[var(--primary-dynamic)] sm:flex-none font-semibold text-primary-foreground hover:bg-[var(--primary-dynamic)]/90 cursor-pointer",
                  tileCard && "sm:flex-1"
                )}
              >
                <Download className="h-4 w-4" />
                Download
              </Button>
            }
          />

          {/* Creates the collection without downloading any images */}
          {addCollection && set.new_collection && (
            <>
              <Button
                variant="secondary"
                className={cn("h-9 flex-1 gap-2 sm:flex-none cursor-pointer", tileCard && "sm:flex-1")}
                onClick={() => setIsCreateCollectionOpen(true)}
              >
                <FolderPlus className="h-4 w-4" />
                Add Collection
              </Button>
              <CreateCollectionDialog
                newCollection={set.new_collection}
                movieTMDBID={set.new_collection.movies[0].tmdb_id}
                open={isCreateCollectionOpen}
                onOpenChange={setIsCreateCollectionOpen}
                onCollectionCreated={setCreatedCollection}
              />
            </>
          )}
        </div>
      </div>

      <CarouselContent>
        <CarouselDisplay
          sets={[set] as SetRef[]}
          includedItems={includedItems || {}}
          dimNotFound={dimNotFound}
          currentTmdbId={mediaItem.tmdb_id}
          libraryTitle={mediaItem.library_title}
        />
      </CarouselContent>
    </Carousel>
  );
}
