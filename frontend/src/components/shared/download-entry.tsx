"use client";

import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { downloadSource, sourceLabel } from "@/helper/format-download-source";
import { formatImageTypeLabels } from "@/helper/format-image-type";
import { setPageHref } from "@/helper/set-page-href";
import { RemoveDownloadHistoryEntry } from "@/services/downloads/history-remove";
import { RetryDownloadHistoryEntry } from "@/services/downloads/history-retry";
import { MoveQueueItemToTop } from "@/services/downloads/queue-move";
import { RemoveItemFromQueue } from "@/services/downloads/queue-remove";
import { ArrowUpToLine, MoreHorizontal, RotateCw, Trash2 } from "lucide-react";
import { toast } from "sonner";

import React from "react";

import { AssetImage } from "@/components/shared/asset-image";
import { ConfirmDestructiveDialog } from "@/components/shared/dialog-destructive-action";
import { ItemCard, type ItemCardChip, type ItemCardSet, selectedTypesList } from "@/components/shared/item-card";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

import { cn } from "@/lib/cn";
import { useMediaStore } from "@/lib/stores/global-store-media-store";

import type { DBPosterSetDetail } from "@/types/database/db-poster-set";
import type { DownloadHistoryEntry, DownloadQueueJob } from "@/types/database/download-queue";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

type DownloadEntryCardProps =
  | {
      mode: "queue";
      job: DownloadQueueJob;
      fetchQueueEntries?: () => Promise<void>;
      canMoveToTop?: boolean; // A waiting job that isn't next
    }
  | {
      mode: "history";
      entry: DownloadHistoryEntry;
      maxRetries: number;
      fetchHistory?: () => Promise<void>;
    };

// countSelectedImages is how many of the sets' images are of a selected type, or the images a job updates when it lists them
const countSelectedImages = (posterSets: DBPosterSetDetail[]) =>
  posterSets.reduce((total, set) => {
    const selected = set.selected_types;
    if (set.only_images?.length) return total + set.only_images.length;
    return (
      total +
      (set.images ?? []).filter((image) => {
        switch (image.type) {
          case "poster":
            return selected.poster;
          case "backdrop":
            return selected.backdrop;
          case "season_poster":
            return image.season_number === 0 ? selected.special_season_poster : selected.season_poster;
          case "titlecard":
            return selected.titlecard;
          default:
            return false;
        }
      }).length
    );
  }, 0);

// failedImageGroups is the failed images by why they failed, each reason once with its images
const failedImageGroups = (images: DownloadHistoryEntry["failed_images"]) => {
  const groups = new Map<string, DownloadHistoryEntry["failed_images"]>();
  for (const image of images) {
    const reason = image.failure_reason || "No reason was given";
    groups.set(reason, [...(groups.get(reason) ?? []), image]);
  }
  // Each reason with its images, runs of episodes shortened like S01 E01–E09 Titlecards
  return [...groups.entries()].map(([reason, group]) => [reason, formatImageTypeLabels(group), group.length] as const);
};

// retryStatus says how many times a failure was retried, and when it's retried next
const retryStatus = (entry: DownloadHistoryEntry, maxRetries: number) => {
  if (!entry.set_id) return "";
  if (entry.next_retry_at) {
    return `Retry ${entry.retry_count + 1} of ${maxRetries} on ${formatDateAndTime(entry.next_retry_at)}`;
  }
  if (entry.retry_count >= maxRetries) {
    return `Retried ${entry.retry_count} ${entry.retry_count === 1 ? "time" : "times"}, no more automatic retries`;
  }
  if (entry.retry_count > 0) return `Retried ${entry.retry_count} of ${maxRetries} times`;
  return "";
};

const DownloadEntryCard: React.FC<DownloadEntryCardProps> = (props) => {
  const { setMediaItem } = useMediaStore();
  const [retrying, setRetrying] = React.useState(false);
  const [moving, setMoving] = React.useState(false);
  const [confirmDelete, setConfirmDelete] = React.useState(false);

  const isQueue = props.mode === "queue";

  const mediaItem: MediaItem | undefined = isQueue ? props.job.item.media_item : undefined;
  const posterSets = isQueue ? (Array.isArray(props.job.item.poster_sets) ? props.job.item.poster_sets : []) : [];

  const collectionImages = isQueue ? props.job.item.collection_images : undefined;
  // An entry with only collection images is shown as its collection
  const collectionOnly = posterSets.length === 0 && !!collectionImages;
  const collectionPoster = collectionImages?.images.find((img) => img.type === "collection_poster");

  const title = collectionOnly
    ? collectionImages!.collection.title
    : isQueue
      ? mediaItem!.title
      : props.entry.media_item_title;
  const year = isQueue ? mediaItem!.year : props.entry.media_item_year;
  const libraryTitle = collectionOnly
    ? collectionImages!.collection.library_title
    : isQueue
      ? mediaItem!.library_title
      : props.entry.library_title;
  const edition = isQueue ? mediaItem!.edition : props.entry.edition;
  const ratingKey = isQueue ? mediaItem!.rating_key : props.entry.rating_key;
  const imageCount = isQueue ? countSelectedImages(posterSets) + (collectionImages?.images.length ?? 0) : 0;

  const onDeleteConfirm = async () => {
    if (isQueue) {
      try {
        const response = await RemoveItemFromQueue(props.job.id);
        if (response.status === "error") {
          toast.error(
            `Error deleting from queue: ${response.error?.message || "Unknown error occurred trying to delete."}`
          );
        } else {
          toast.success(response.data?.result || "Successfully deleted from queue.");
        }
      } catch (error) {
        toast.error(
          `Error deleting from queue: ${error instanceof Error ? error.message : "Unknown error occurred trying to delete."}`
        );
      }
      if (props.fetchQueueEntries) {
        await props.fetchQueueEntries();
      }
    } else {
      try {
        const response = await RemoveDownloadHistoryEntry(props.entry.id);
        if (response.status === "error") {
          toast.error(`Error deleting history entry: ${response.error?.message || "Unknown error occurred."}`);
        } else {
          toast.success(response.data?.result || "Successfully deleted history entry.");
        }
      } catch (error) {
        toast.error(
          `Error deleting history entry: ${error instanceof Error ? error.message : "Unknown error occurred."}`
        );
      }
      if (props.fetchHistory) {
        await props.fetchHistory();
      }
    }
  };

  // onMoveToTop makes the job the next one to download
  const onMoveToTop = async () => {
    if (!isQueue) return;
    setMoving(true);
    const response = await MoveQueueItemToTop(props.job.id);
    if (response.status === "error") {
      toast.error(`Error moving to the top: ${response.error?.message || "Unknown error occurred."}`);
    }
    setMoving(false);
  };

  // onRetry adds the failed set back to the Download Queue
  const onRetry = async () => {
    if (isQueue) return;
    setRetrying(true);
    try {
      const response = await RetryDownloadHistoryEntry(props.entry.id);
      if (response.status === "error") {
        toast.error(`Error retrying download: ${response.error?.message || "Unknown error occurred."}`);
      } else {
        toast.success(response.data?.result || "Added to the Download Queue.");
        if (props.fetchHistory) await props.fetchHistory();
      }
    } catch (error) {
      toast.error(`Error retrying download: ${error instanceof Error ? error.message : "Unknown error occurred."}`);
    }
    setRetrying(false);
  };

  // The poster, the collection's poster for an entry with only collection images
  const poster = collectionOnly ? (
    collectionPoster ? (
      <AssetImage image={collectionPoster} imageType="mediux" aspect="poster" className="w-full" frame={false} />
    ) : null
  ) : ratingKey ? (
    <AssetImage
      image={isQueue ? mediaItem! : ({ rating_key: ratingKey } as MediaItem)}
      imageType="item"
      className="w-full"
      frame={false}
    />
  ) : null;

  // The title opens the media item page
  const titleLink = collectionOnly
    ? {}
    : isQueue
      ? { titleHref: "/media-item/", onTitleClick: () => setMediaItem(mediaItem!) }
      : ratingKey
        ? {
            titleHref: "/media-item/",
            onTitleClick: () =>
              setMediaItem({
                tmdb_id: props.entry.tmdb_id,
                library_title: props.entry.library_title,
                edition: props.entry.edition,
                rating_key: ratingKey,
                type: props.entry.media_item_type,
                title: props.entry.media_item_title,
                year: props.entry.media_item_year,
              } as MediaItem),
          }
        : {};

  const details = [
    collectionOnly ? "Collection" : year ? String(year) : "",
    libraryTitle,
    collectionOnly ? "" : edition,
  ]
    .filter(Boolean)
    .map(String);

  // What added it, and on the Failed tab how it went
  const source = isQueue ? downloadSource(props.job.item.source) : props.entry.source;
  const chips: ItemCardChip[] = [
    ...(!isQueue
      ? [
          {
            key: "status",
            label: props.entry.status === "error" ? "Error" : props.entry.status === "warning" ? "Warning" : "Done",
            tone: (props.entry.status === "error" ? "red" : props.entry.status === "warning" ? "amber" : "green") as
              "red" | "amber" | "green",
          },
        ]
      : []),
    ...(source ? [{ key: "source", label: sourceLabel(source), tone: "muted" as const }] : []),
    // A retry of a failed download
    ...(isQueue && props.job.item.retry
      ? [
          {
            key: "retry",
            label: "Retry",
            tone: "amber" as const,
            title: props.job.item.retry.manual
              ? "Retried from the Failed tab"
              : `Retry ${props.job.item.retry.number} of 3, done automatically`,
          },
        ]
      : []),
  ];

  const sets: ItemCardSet[] = isQueue
    ? posterSets.map((set) => ({
        key: set.id,
        creator: set.creator,
        setID: set.id,
        title: set.title,
        href: setPageHref({ id: set.id, type: set.type, libraryTitle, tmdbID: mediaItem?.tmdb_id, edition }),
      }))
    : props.entry.set_id
      ? [
          {
            key: props.entry.set_id,
            creator: props.entry.set_creator,
            setID: props.entry.set_id,
            title: props.entry.set_title,
            href: setPageHref({
              id: props.entry.set_id,
              // A movie's set can be a movie or collection set, the backend finds which
              type: props.entry.media_item_type === "show" ? "show" : "",
              libraryTitle,
              tmdbID: props.entry.tmdb_id,
              edition,
            }),
          },
        ]
      : [];

  // How many images it downloads, or how the download went
  const info: React.ReactNode[] = [];
  let imageTypes: string[] | undefined = undefined;
  if (isQueue) {
    imageTypes = selectedTypesList(
      posterSets.map((set) => set.selected_types),
      collectionImages
        ? collectionImages.images.map((img) =>
            img.type === "collection_backdrop" ? "Collection Backdrop" : "Collection Poster"
          )
        : []
    );
    info.push(`${imageCount} ${imageCount === 1 ? "image" : "images"} to download`);
    if (collectionImages && !collectionOnly) info.push(`Collection: ${collectionImages.collection.title}`);
  } else {
    info.push(
      <>
        <span className="text-green-400">{props.entry.images_succeeded} downloaded</span>
        {props.entry.images_failed > 0 && (
          <>
            {" · "}
            <span className="text-red-400">{props.entry.images_failed} failed</span>
          </>
        )}
        {props.entry.warning_count > 0 && (
          <>
            {" · "}
            <span className="text-amber-300">
              {props.entry.warning_count} {props.entry.warning_count === 1 ? "warning" : "warnings"}
            </span>
          </>
        )}
      </>
    );
    const retry = retryStatus(props.entry, props.maxRetries);
    if (retry) info.push(retry);
  }

  const failedImages = !isQueue ? props.entry.failed_images : [];

  return (
    <ItemCard
      poster={poster}
      title={title}
      {...titleLink}
      details={details}
      menu={
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              aria-label="Actions"
              className="h-8 w-8 cursor-pointer hover:bg-muted/50 focus:bg-muted/50"
            >
              <MoreHorizontal />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            {/* Retry, only a failure with a set can be retried */}
            {!isQueue && props.entry.set_id && (
              <DropdownMenuItem className="cursor-pointer" disabled={retrying} onClick={onRetry}>
                <RotateCw className={cn("ml-2", retrying && "animate-spin")} />
                Retry
              </DropdownMenuItem>
            )}

            {/* Move to Top, for a waiting job */}
            {isQueue && props.canMoveToTop && (
              <DropdownMenuItem className="cursor-pointer" disabled={moving} onClick={onMoveToTop}>
                <ArrowUpToLine className="ml-2" />
                Move to Top
              </DropdownMenuItem>
            )}

            <DropdownMenuItem className="text-destructive cursor-pointer" onClick={() => setConfirmDelete(true)}>
              <Trash2 className="ml-2" />
              {isQueue ? "Remove" : "Delete"}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      }
      chips={chips}
      sets={sets}
      info={info}
      types={imageTypes}
      more={
        failedImages.length > 0
          ? {
              label: `Show the ${failedImages.length} failed ${failedImages.length === 1 ? "image" : "images"}`,
              content: (
                <ul className="space-y-2.5">
                  {failedImageGroups(failedImages).map(([reason, labels, count]) => (
                    <li key={reason} className="space-y-0.5">
                      <p className="font-medium text-red-400">
                        {reason}
                        {count > 1 && <span className="font-normal text-red-400/70"> ({count})</span>}
                      </p>
                      <ul className="text-muted-foreground">
                        {labels.map((label) => (
                          <li key={label}>{label}</li>
                        ))}
                      </ul>
                    </li>
                  ))}
                </ul>
              ),
            }
          : undefined
      }
    >
      <ConfirmDestructiveDialog
        open={confirmDelete}
        onOpenChange={setConfirmDelete}
        confirmText={isQueue ? "Remove" : "Delete Entry"}
        title={isQueue ? "Remove from the Download Queue?" : "Delete History Entry?"}
        description={
          isQueue
            ? props.job.status === "processing"
              ? "This item is downloading. It stops once the images already downloading finish, and the set isn't saved. This action cannot be undone."
              : "Are you sure you want to remove this item from the download queue? This action cannot be undone."
            : "Are you sure you want to delete this download history entry? This action cannot be undone."
        }
        onConfirm={onDeleteConfirm}
      />
    </ItemCard>
  );
};

export default DownloadEntryCard;
