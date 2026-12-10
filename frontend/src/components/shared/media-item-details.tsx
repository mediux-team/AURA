import type { CollectionItem } from "@/app/collections/page";
import { IgnoreItemInDB, StopIgnoringItemInDB } from "@/services/database/ignore";
import { WatchItemInDB } from "@/services/database/watch";
import type { ItemPageLink } from "@/services/mediaserver/get-media-item-details";
import {
  Bell,
  BellOff,
  Check,
  ChevronDown,
  Database,
  EyeClosedIcon,
  EyeOffIcon,
  FileIcon,
  FolderInput,
  FolderPlus,
  ImageIcon,
  RefreshCcw,
  Star,
  Trash2,
} from "lucide-react";
import { toast } from "sonner";

import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate } from "react-router";

import { AddToCollectionDialog, type CollectionToAddTo } from "@/components/shared/add-to-collection-dialog";
import { AssetImage } from "@/components/shared/asset-image";
import { CreateCollectionDialog } from "@/components/shared/create-collection-dialog";
import { ViewCurrentImagesModal } from "@/components/shared/media-item-images-modal";
import { MediaItemRatingModal } from "@/components/shared/media-item-rating-modal";
import { MediaItemRatings } from "@/components/shared/media-item-ratings";
import { RefreshMetadataModal } from "@/components/shared/media-item-refresh-modal";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { H1 } from "@/components/ui/typography";

import { cn } from "@/lib/cn";
import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";
import type { NewCollection } from "@/types/media-and-posters/sets";

// formatRuntime is a duration in milliseconds like 2h 43m
const formatRuntime = (ms: number) => {
  const minutes = Math.round(ms / 60000);
  const hours = Math.floor(minutes / 60);
  return hours > 0 ? `${hours}h ${minutes % 60}m` : `${minutes}m`;
};

// formatFileSize is a file size like 61.2 GB
const formatFileSize = (bytes: number) =>
  bytes >= 1024 ** 3 ? `${(bytes / 1024 ** 3).toFixed(1)} GB` : `${(bytes / 1024 ** 2).toFixed(0)} MB`;

type MediaItemDetailsProps = {
  mediaItem?: MediaItem;

  status: string;
  otherMediaItem: MediaItem | null;
  posterImageKeys?: string[];
  serverType: string;
  itemPageLinks?: ItemPageLink[]; // The item's page on each media server that has it, the main one first

  existsInDB: boolean;
  ignoredInDB?: boolean;
  ignoredMode?: string;
  onIgnoreChange?: (ignored: boolean, mode: string) => void; // The ignore status was changed here
  currentSetsAvailable?: string[];
  newCollection?: NewCollection; // The collection a collection set can create, when the media server doesn't have it
  onCollectionCreated?: (collection: CollectionItem) => void;
  collectionsToAddTo?: CollectionToAddTo[]; // The collections you have for the movie's TMDB collection that don't have it
  onAddedToCollection?: (collection: CollectionItem) => void;
  withoutTMDB?: boolean; // The item has no TMDB ID, so it can't be saved or ignored
};

export function MediaItemDetails({
  mediaItem,
  status,
  otherMediaItem,
  posterImageKeys,
  serverType,
  itemPageLinks,
  existsInDB,
  ignoredInDB,
  ignoredMode,
  onIgnoreChange,
  currentSetsAvailable = [],
  newCollection,
  onCollectionCreated,
  collectionsToAddTo = [],
  onAddedToCollection,
  withoutTMDB = false,
}: MediaItemDetailsProps) {
  const [isInDBLocal, setIsInDBLocal] = useState(existsInDB);
  // On a touch screen the Actions menu opens on a tap, not when a scroll starts on it
  const [actionsOpen, setActionsOpen] = useState(false);
  const actionsPointer = useRef("");
  const [isIgnoredLocal, setIsIgnoredLocal] = useState(ignoredInDB);
  const [ignoreModeLocal, setIgnoreModeLocal] = useState(ignoredMode);

  const navigate = useNavigate();
  const { setMediaItem } = useMediaStore();
  const { setSearchQuery } = useSearchQueryStore();

  const [currentPosterIndex, setCurrentPosterIndex] = useState(0);
  const [isSummaryOpen, setIsSummaryOpen] = useState(false);
  // Whether the summary is cut off at three lines, so More shows
  const summaryRef = useRef<HTMLParagraphElement>(null);
  const [isSummaryClamped, setIsSummaryClamped] = useState(false);

  // Action Modals
  const [isRefreshMetadataModalOpen, setIsRefreshMetadataModalOpen] = useState(false);
  const [isRatingModalOpen, setIsRatingModalOpen] = useState(false);
  const [isViewCurrentImagesModalOpen, setIsViewCurrentImagesModalOpen] = useState(false);
  const [isCreateCollectionOpen, setIsCreateCollectionOpen] = useState(false);
  const [isAddToCollectionOpen, setIsAddToCollectionOpen] = useState(false);

  // The item whose logo loaded, and whose logo the media server doesn't have
  const [logoLoadedKey, setLogoLoadedKey] = useState("");
  const [logoFailedKey, setLogoFailedKey] = useState("");

  const touchStartXRef = useRef<number | undefined>(undefined);
  const mouseStartXRef = useRef<number | undefined>(undefined);

  const title = mediaItem?.title || "";
  const year = mediaItem?.year || 0;
  const contentRating = mediaItem?.content_rating || "";
  const mediaItemType = mediaItem?.type || "";
  const summary = mediaItem?.summary || "";
  const tmdbID = mediaItem?.tmdb_id || "";
  const libraryTitle = mediaItem?.library_title || "";
  const seasonCount = mediaItemType === "show" ? mediaItem?.series?.season_count || 0 : 0;
  const episodeCount = mediaItemType === "show" ? mediaItem?.series?.episode_count || 0 : 0;
  const moviePath = mediaItem?.movie?.file?.path || "N/A";
  const movieSize = mediaItem?.movie?.file?.size || 0;
  const movieDuration = mediaItem?.movie?.file?.duration || 0;
  // The rating just saved, shown until the item is loaded again
  const [savedRating, setSavedRating] = useState<{ ratingKey: string; rating: string } | null>(null);
  const ratedHere = savedRating && savedRating.ratingKey === mediaItem?.rating_key ? savedRating.rating : null;
  const itemGuids = mediaItem?.guids;
  const guids = useMemo(
    () =>
      ratedHere === null
        ? itemGuids || []
        : [
            ...(itemGuids || []).filter((guid) => guid.provider !== "user"),
            ...(ratedHere ? [{ provider: "user", rating: ratedHere }] : []),
          ],
    [itemGuids, ratedHere]
  );
  // The same object while nothing changes, so the open rating modal keeps its stars
  const ratingItem = useMemo(() => (mediaItem ? { ...mediaItem, guids } : null), [mediaItem, guids]);

  // More shows when the summary is cut off
  useEffect(() => {
    const element = summaryRef.current;
    if (!element || isSummaryOpen) return;
    const check = () => setIsSummaryClamped(element.scrollHeight > element.clientHeight + 1);
    check();
    const observer = new ResizeObserver(check);
    observer.observe(element);
    return () => observer.disconnect();
  }, [summary, isSummaryOpen]);

  // Sync when parent prop changes (e.g. route change or external update)
  // The item is in the list too, so the next item doesn't keep this one's local changes
  useEffect(() => {
    setIsInDBLocal(existsInDB);
    setIsIgnoredLocal(ignoredInDB || false);
    setIgnoreModeLocal(ignoredMode || "");
  }, [existsInDB, ignoredInDB, ignoredMode, mediaItem?.rating_key, tmdbID, libraryTitle]);

  // Notify on New Sets, off for another item until its details say it's on
  const [isWatchingLocal, setIsWatchingLocal] = useState(false);
  useEffect(() => {
    setIsWatchingLocal(false);
  }, [mediaItem?.rating_key, tmdbID, libraryTitle]);
  useEffect(() => {
    if (mediaItem?.watching_new_sets) setIsWatchingLocal(true);
  }, [mediaItem?.watching_new_sets]);

  const handleWatchClick = async (watch: boolean) => {
    if (!mediaItem) return;
    const resp = await WatchItemInDB(mediaItem.tmdb_id, mediaItem.library_title, mediaItem.edition, watch);
    if (resp.status === "error") {
      toast.error(
        watch
          ? `Couldn't turn on new set notifications for '${title}'`
          : `Couldn't turn off new set notifications for '${title}'`,
        {
          description: resp.error?.message,
        }
      );
      return;
    }
    setIsWatchingLocal(watch);
    toast.success(
      watch ? `You'll be notified about new sets for '${title}'` : `No longer notifying about new sets for '${title}'`
    );
  };

  const updateIgnoredInDB = (next: boolean) => {
    setIsIgnoredLocal(next); // local optimistic
  };

  const updateIgnoreModeInDB = (next: string) => {
    setIgnoreModeLocal(next); // local optimistic
  };

  const handleSavedSetsPageClick = () => {
    if (isInDBLocal) {
      setSearchQuery(`${title} Y:${year}: ID:${tmdbID}: L:${libraryTitle}:`);
      navigate("/saved-items");
    }
  };

  const handleAddToIgnoredClick = async (ignoreMode: string) => {
    const addToDBResp = await IgnoreItemInDB(
      tmdbID,
      libraryTitle,
      ignoreMode,
      currentSetsAvailable,
      mediaItem?.edition || ""
    );
    if (addToDBResp.status === "error") {
      toast.error(`Failed to add '${title}' to DB: ${addToDBResp.error?.message || "Unknown error"}`);
      return;
    }

    updateIgnoredInDB(true);
    updateIgnoreModeInDB(ignoreMode);
    onIgnoreChange?.(true, ignoreMode);
    let toastMessage = "";
    if (ignoreMode === "always") {
      toastMessage = `Will always ignore '${title}'`;
    } else if (ignoreMode === "until-set-available") {
      toastMessage = `Will ignore '${title}' until a set is available`;
    } else if (ignoreMode === "until-new-set-available") {
      toastMessage = `Will ignore '${title}' until a new set is available`;
    }
    toast.success(toastMessage);
  };

  const handleStopIgnoringClick = async () => {
    if (!mediaItem) {
      toast.error("Media item data is missing");
      return;
    }

    const addToDBResp = await StopIgnoringItemInDB(mediaItem.tmdb_id, mediaItem.library_title, mediaItem.edition);
    if (addToDBResp.status === "error") {
      toast.error(`Failed to stop ignoring '${title}'`);
      return;
    }
    updateIgnoredInDB(false);
    onIgnoreChange?.(false, "");
    toast.success(`No longer ignoring '${title}'`);
  };

  // Swiping the poster shows the item's other posters, a double click goes back to the first
  const showPoster = (step: number) => {
    if (!posterImageKeys?.length) return;
    setCurrentPosterIndex((prev) => (prev + step + posterImageKeys.length) % posterImageKeys.length);
  };
  const swipe = (startX: number | undefined, endX: number) => {
    if (startX === undefined) return;
    if (endX - startX > 50) showPoster(-1);
    else if (startX - endX > 50) showPoster(1);
  };
  const hasPoster = !!posterImageKeys && posterImageKeys.length > 0;

  const statusLower = status.toLowerCase();
  const statusClass = statusLower.startsWith("returning")
    ? "text-green-400"
    : ["ended", "cancelled", "canceled"].includes(statusLower)
      ? "text-red-400"
      : "";

  // The details in three rows on a phone: year, library and rating, then the status, runtime and edition, then the seasons and episodes
  const detailRows: React.ReactNode[][] = [[], [], []];
  if (year) detailRows[0].push(<span key="year">{year}</span>);
  if (libraryTitle) detailRows[0].push(<span key="library">{libraryTitle}</span>);
  if (contentRating)
    detailRows[0].push(
      <span key="content-rating" className="rounded border border-muted-foreground/50 px-1.5 text-xs leading-5">
        {contentRating}
      </span>
    );
  if (status && !(mediaItemType === "movie" && statusLower === "released"))
    detailRows[1].push(
      <span key="status" className={statusClass}>
        {statusLower.startsWith("returning") ? "Continuing" : status}
      </span>
    );
  if (mediaItemType === "movie" && movieDuration > 0)
    detailRows[1].push(<span key="runtime">{formatRuntime(movieDuration)}</span>);
  if (mediaItem?.edition) detailRows[1].push(<span key="edition">{mediaItem.edition}</span>);
  if (seasonCount > 0)
    detailRows[2].push(
      <span key="seasons">
        {seasonCount} {seasonCount === 1 ? "season" : "seasons"}
      </span>
    );
  if (episodeCount > 0)
    detailRows[2].push(
      <span key="episodes">
        {episodeCount} {episodeCount === 1 ? "episode" : "episodes"}
      </span>
    );
  const shownDetailRows = detailRows.filter((row) => row.length > 0);
  const withDots = (items: React.ReactNode[], key: string) =>
    items.flatMap((item, index) =>
      index === 0
        ? [item]
        : [
            <span key={`${key}-dot-${index}`} aria-hidden="true">
              ·
            </span>,
            item,
          ]
    );

  return (
    <div className="pt-24 lg:pt-36">
      <div
        className={cn(
          "grid gap-x-4 gap-y-5 lg:gap-x-9",
          hasPoster
            ? "grid-cols-[120px_minmax(0,1fr)] sm:grid-cols-[160px_minmax(0,1fr)] lg:grid-cols-[220px_minmax(0,1fr)]"
            : "grid-cols-1"
        )}
      >
        {/* Poster */}
        {hasPoster && (
          <div
            className="self-end lg:row-span-2"
            onDoubleClick={() => setCurrentPosterIndex(0)}
            onTouchStart={(e) => {
              touchStartXRef.current = e.touches[0].clientX;
            }}
            onTouchEnd={(e) => {
              swipe(touchStartXRef.current, e.changedTouches[0].clientX);
              touchStartXRef.current = undefined;
            }}
            onMouseDown={(e) => {
              mouseStartXRef.current = e.clientX;
            }}
            onMouseUp={(e) => {
              swipe(mouseStartXRef.current, e.clientX);
              mouseStartXRef.current = undefined;
            }}
          >
            <AssetImage
              image={`/api/images/media/item?rating_key=${mediaItem?.rating_key}&image_rating_key=${posterImageKeys[currentPosterIndex]}&image_type=poster&cb=${Date.now()}`}
              imageType="url"
              className="w-full h-auto rounded-xl shadow-2xl shadow-black/50 select-none"
            />
          </div>
        )}

        {/* Title and details */}
        <div className="flex min-w-0 flex-col gap-2 self-end lg:gap-3">
          {/* The logo replaces the title once it loads */}
          {mediaItem?.rating_key && logoFailedKey !== mediaItem.rating_key && (
            <img
              key={mediaItem.rating_key}
              src={`/api/images/media/item?rating_key=${mediaItem.rating_key}&image_type=logo`}
              alt={title}
              width={800}
              height={400}
              loading="eager"
              className={cn(
                "h-auto max-h-24 w-auto max-w-full object-contain object-left drop-shadow-lg sm:max-h-28 lg:max-h-24 lg:max-w-sm",
                logoLoadedKey !== mediaItem.rating_key && "hidden"
              )}
              onLoad={() => setLogoLoadedKey(mediaItem.rating_key)}
              onError={() => setLogoFailedKey(mediaItem.rating_key)}
            />
          )}
          <H1
            className={cn(
              "mb-0 leading-tight",
              title.length > 28 ? "text-2xl lg:text-5xl" : "text-3xl lg:text-6xl",
              logoLoadedKey === mediaItem?.rating_key && "sr-only"
            )}
          >
            {title}
          </H1>
          {/* One row each on a phone, one line on bigger screens */}
          {shownDetailRows.length > 0 && (
            <div className="flex flex-col gap-1 text-sm text-muted-foreground sm:flex-row sm:flex-wrap sm:items-center sm:gap-x-2 lg:text-base">
              {shownDetailRows.map((row, rowIndex) => (
                <p key={rowIndex} className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  {rowIndex > 0 && (
                    <span className="hidden sm:inline" aria-hidden="true">
                      ·
                    </span>
                  )}
                  {withDots(row, `row-${rowIndex}`)}
                </p>
              ))}
            </div>
          )}
        </div>

        {/* Ratings, summary and status, under the poster on a phone */}
        <div className={cn("flex min-w-0 flex-col gap-4", hasPoster && "col-span-2 lg:col-span-1 lg:col-start-2")}>
          <MediaItemRatings
            guids={guids}
            mediaItemType={mediaItemType}
            title={title}
            serverType={serverType}
            itemPageLinks={itemPageLinks}
          />

          {summary && (
            <div className="flex max-w-[60ch] flex-col items-start gap-1">
              <p
                ref={summaryRef}
                className={cn("text-base leading-relaxed text-foreground/90", !isSummaryOpen && "line-clamp-3")}
              >
                {summary}
              </p>
              {(isSummaryClamped || isSummaryOpen) && (
                <button
                  type="button"
                  className="text-sm font-semibold text-[var(--primary-dynamic)] hover:underline cursor-pointer"
                  onClick={() => setIsSummaryOpen((open) => !open)}
                >
                  {isSummaryOpen ? "Less" : "More"}
                </button>
              )}
            </div>
          )}

          {/* Status, library and actions */}
          <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
            {/* The status badges, on their own line on a phone */}
            {!withoutTMDB && (
              <div className="flex flex-wrap items-center gap-2 max-sm:w-full empty:hidden">
                {mediaItem && isIgnoredLocal ? (
                  <span
                    className={cn(
                      "inline-flex h-8 items-center gap-1.5 rounded-full px-3 text-sm font-medium",
                      ignoreModeLocal === "always"
                        ? "bg-red-500/15 text-red-400"
                        : ignoreModeLocal === "until-set-available"
                          ? "bg-orange-500/15 text-orange-400"
                          : "bg-yellow-500/15 text-yellow-400"
                    )}
                  >
                    {ignoreModeLocal === "always" ? <EyeOffIcon size={14} /> : <EyeClosedIcon size={14} />}
                    {ignoreModeLocal === "always"
                      ? "Always ignored"
                      : ignoreModeLocal === "until-set-available"
                        ? "Ignored until a set is available"
                        : "Ignored until a new set is available"}
                  </span>
                ) : mediaItem && isInDBLocal ? (
                  <button
                    type="button"
                    className="inline-flex h-8 items-center gap-1.5 rounded-full bg-green-500/15 px-3 text-sm font-medium text-green-400 hover:bg-green-500/25 cursor-pointer"
                    onClick={handleSavedSetsPageClick}
                  >
                    <Check size={14} />
                    In database
                  </button>
                ) : mediaItem ? (
                  <span className="inline-flex h-8 items-center gap-1.5 rounded-full bg-muted px-3 text-sm text-muted-foreground">
                    <Database size={14} />
                    Not in database
                  </span>
                ) : null}
                {mediaItem && isWatchingLocal && (
                  <span className="inline-flex h-8 items-center gap-1.5 rounded-full bg-sky-500/15 px-3 text-sm font-medium text-sky-400">
                    <Bell size={14} />
                    Notifying on new sets
                  </span>
                )}
              </div>
            )}

            {otherMediaItem && (
              <span className="text-sm text-muted-foreground">
                {"Also in "}
                <Link
                  to={"/media-item/"}
                  onClick={() => {
                    setMediaItem(otherMediaItem);
                    navigate("/media-item/");
                  }}
                  className="text-[var(--primary-dynamic)] hover:underline"
                >
                  {otherMediaItem.library_title}
                </Link>
              </span>
            )}

            {mediaItemType === "movie" && mediaItem?.movie?.file?.path && (
              <Popover>
                <PopoverTrigger asChild>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-8 gap-1.5 px-2 text-muted-foreground cursor-pointer max-sm:px-0 max-sm:hover:bg-transparent"
                  >
                    <FileIcon className="h-4 w-4" />
                    File
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="start" className="w-[min(90vw,420px)] space-y-2 text-sm">
                  <p className="break-all text-foreground">{moviePath}</p>
                  <p className="text-muted-foreground">
                    {[movieSize ? formatFileSize(movieSize) : "", movieDuration ? formatRuntime(movieDuration) : ""]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                </PopoverContent>
              </Popover>
            )}

            {/* Saving, ignoring and the other actions need a TMDB ID */}
            {!withoutTMDB && (
              <DropdownMenu open={actionsOpen} onOpenChange={setActionsOpen}>
                <DropdownMenuTrigger
                  asChild
                  onPointerDown={(e) => {
                    actionsPointer.current = e.pointerType;
                    if (e.pointerType === "touch") e.preventDefault();
                  }}
                  onClick={() => {
                    if (actionsPointer.current === "touch") setActionsOpen((open) => !open);
                    actionsPointer.current = "";
                  }}
                >
                  <Button variant="outline" className="h-10 w-full gap-2 px-4 cursor-pointer sm:ml-auto sm:w-auto">
                    Actions
                    <ChevronDown className="h-4 w-4 opacity-80" />
                  </Button>
                </DropdownMenuTrigger>

                <DropdownMenuContent align="start" side="bottom" className="min-w-[220px]">
                  <DropdownMenuItem className="cursor-pointer" onSelect={() => setIsRefreshMetadataModalOpen(true)}>
                    <RefreshCcw className="mr-2 h-4 w-4" />
                    Refresh Metadata
                  </DropdownMenuItem>
                  {/* Rating is only supported for Plex and Silo */}
                  {(serverType === "Plex" || serverType === "Silo") && (
                    <DropdownMenuItem className="cursor-pointer" onSelect={() => setIsRatingModalOpen(true)}>
                      <Star className="mr-2 h-4 w-4" />
                      Rate {mediaItemType === "movie" ? "Movie" : "Show"}
                    </DropdownMenuItem>
                  )}
                  {newCollection && mediaItemType === "movie" && (
                    <DropdownMenuItem className="cursor-pointer" onSelect={() => setIsCreateCollectionOpen(true)}>
                      <FolderPlus className="mr-2 h-4 w-4" />
                      Create Collection
                    </DropdownMenuItem>
                  )}
                  {collectionsToAddTo.length > 0 && mediaItemType === "movie" && (
                    <DropdownMenuItem className="cursor-pointer" onSelect={() => setIsAddToCollectionOpen(true)}>
                      <FolderInput className="mr-2 h-4 w-4" />
                      Add to Collection
                    </DropdownMenuItem>
                  )}
                  {mediaItem && mediaItem.type === "show" && mediaItem.series && (
                    <DropdownMenuItem className="cursor-pointer" onSelect={() => setIsViewCurrentImagesModalOpen(true)}>
                      <ImageIcon className="mr-2 h-4 w-4" />
                      View Current Images
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuSeparator />
                  {(isInDBLocal || isWatchingLocal) && (
                    <DropdownMenuItem
                      className="cursor-pointer"
                      onSelect={() => {
                        void handleWatchClick(!isWatchingLocal);
                      }}
                    >
                      {isWatchingLocal ? <BellOff className="mr-2 h-4 w-4" /> : <Bell className="mr-2 h-4 w-4" />}
                      {isWatchingLocal ? "Stop Notifying on New Sets" : "Notify on New Sets"}
                    </DropdownMenuItem>
                  )}
                  {isInDBLocal ? (
                    <DropdownMenuItem
                      className="cursor-pointer"
                      onSelect={() => {
                        setSearchQuery(`${title} Y:${year}: ID:${tmdbID}: L:${libraryTitle}:`);
                        navigate("/saved-items");
                      }}
                    >
                      <Database className="mr-2 h-4 w-4" />
                      View in Saved Items
                    </DropdownMenuItem>
                  ) : isIgnoredLocal ? (
                    <DropdownMenuItem
                      className="cursor-pointer"
                      onSelect={() => {
                        void handleStopIgnoringClick();
                      }}
                    >
                      <Trash2 className="mr-2 h-4 w-4" />
                      Remove Ignore Status
                    </DropdownMenuItem>
                  ) : (
                    <>
                      <DropdownMenuItem
                        className="cursor-pointer text-destructive focus:text-destructive"
                        onSelect={() => {
                          void handleAddToIgnoredClick("always");
                        }}
                      >
                        <EyeOffIcon className="text-red-500" size={20} />
                        Always Ignore
                      </DropdownMenuItem>

                      {!mediaItem?.has_mediux_sets && currentSetsAvailable.length === 0 && (
                        <DropdownMenuItem
                          className="cursor-pointer text-orange-500 focus:text-orange-800"
                          onSelect={() => {
                            void handleAddToIgnoredClick("until-set-available");
                          }}
                        >
                          <EyeClosedIcon className="text-orange-500" size={20} />
                          Ignore Until Set is Available
                        </DropdownMenuItem>
                      )}

                      {currentSetsAvailable.length > 0 && (
                        <DropdownMenuItem
                          className="cursor-pointer text-yellow-500 focus:text-yellow-800"
                          onSelect={() => {
                            void handleAddToIgnoredClick("until-new-set-available");
                          }}
                        >
                          <EyeClosedIcon className="text-yellow-500" size={20} />
                          Ignore Until New Set is Available
                        </DropdownMenuItem>
                      )}
                    </>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </div>
        </div>
      </div>

      {/*	Action Modals */}
      {/* Refresh Metadata Modal */}
      {mediaItem && (
        <RefreshMetadataModal
          mediaItem={mediaItem}
          isOpen={isRefreshMetadataModalOpen}
          onClose={() => setIsRefreshMetadataModalOpen(false)}
        />
      )}

      {/* Rating Modal */}
      {mediaItem && (
        <MediaItemRatingModal
          mediaItem={ratingItem ?? mediaItem}
          isOpen={isRatingModalOpen}
          onClose={() => setIsRatingModalOpen(false)}
          onSaved={(rating) =>
            // Media servers keep ratings out of 10
            setSavedRating({ ratingKey: mediaItem.rating_key, rating: rating > 0 ? String(rating * 2) : "" })
          }
        />
      )}

      {/* Create Collection */}
      {newCollection && tmdbID && (
        <CreateCollectionDialog
          newCollection={newCollection}
          movieTMDBID={tmdbID}
          open={isCreateCollectionOpen}
          onOpenChange={setIsCreateCollectionOpen}
          onCollectionCreated={onCollectionCreated}
        />
      )}

      {/* Add to Collection */}
      {collectionsToAddTo.length > 0 && tmdbID && (
        <AddToCollectionDialog
          choices={collectionsToAddTo}
          movieTMDBID={tmdbID}
          open={isAddToCollectionOpen}
          onOpenChange={setIsAddToCollectionOpen}
          onAdded={onAddedToCollection}
        />
      )}

      {/* View Current Images Modal */}
      {mediaItem && mediaItem.type === "show" && mediaItem.series && (
        <ViewCurrentImagesModal
          mediaItem={mediaItem}
          isOpen={isViewCurrentImagesModalOpen}
          onClose={() => setIsViewCurrentImagesModalOpen(false)}
        />
      )}
    </div>
  );
}
