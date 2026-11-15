"use client";

import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { setPageHref } from "@/helper/set-page-href";
import {
  AlertTriangle,
  ArrowBigUpDash,
  Delete,
  DownloadCloudIcon,
  Edit,
  MoreHorizontal,
  RefreshCcw,
  RefreshCwOff,
} from "lucide-react";
import { toast } from "sonner";

import React, { useMemo, useState } from "react";

import { AssetImage } from "@/components/shared/asset-image";
import { ItemCard, type ItemCardIcon, selectedTypesList } from "@/components/shared/item-card";
import Loader from "@/components/shared/loader";
import {
  SavedSetDeleteModal,
  SavedSetEditModal,
  onCloseSavedSetsEditDeleteModals,
  refreshPosterSet,
  savedSetsConfirmDelete,
  savedSetsConfirmEdit,
  upgradeSavedItem,
} from "@/components/shared/saved-sets-shared";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import type { APIResponse } from "@/types/api/api-response";
import type { DBSavedItem } from "@/types/database/db-poster-set";
import type { SelectedTypes } from "@/types/media-and-posters/media-item-and-library";
import type { IncludedItem, SetRef } from "@/types/media-and-posters/sets";

export function hasSelectedTypesOverlapOnAutoDownload(
  posterSets: { selected_types: SelectedTypes; auto_download: boolean }[]
): boolean {
  const typeToAutoDownloadSet = new Map<string, boolean>();
  for (const set of posterSets) {
    if (!set.auto_download) continue;
    if (!Array.isArray(set.selected_types)) continue;
    for (const type of set.selected_types) {
      if (type && typeToAutoDownloadSet.has(type)) {
        return true;
      }
      typeToAutoDownloadSet.set(type, true);
    }
  }
  return false;
}

// savedSetIcons shows whether the item is checked by Auto Download, and whether Automatically Upgrade Sets can replace its sets
export const savedSetIcons = (
  posterSets: { auto_download: boolean; no_auto_upgrade?: boolean; selected_types: SelectedTypes }[],
  autoUpgradeSets: boolean
): ItemCardIcon[] => {
  const autoDownload = posterSets.some((set) => set.auto_download);
  const upgradable = posterSets.some((set) => !set.no_auto_upgrade);
  return [
    autoDownload
      ? {
          key: "auto-download",
          icon: RefreshCcw,
          tone: "green",
          label: "Auto Download is on, the item is checked for new images on your Auto Download schedule",
        }
      : {
          key: "auto-download",
          icon: RefreshCwOff,
          tone: "muted",
          label: "Auto Download is off, turn it on for a set with Edit",
        },
    !autoUpgradeSets
      ? {
          key: "auto-upgrade",
          icon: ArrowBigUpDash,
          tone: "muted",
          label: "Automatically Upgrade Sets is off in your preferences",
        }
      : upgradable
        ? {
            key: "auto-upgrade",
            icon: ArrowBigUpDash,
            tone: "green",
            label: "Auto Upgrade is on, a favorite creator's set replaces this one when there is one",
          }
        : {
            key: "auto-upgrade",
            icon: ArrowBigUpDash,
            tone: "muted",
            label: "Kept, Automatically Upgrade Sets doesn't replace this set",
          },
    ...(hasSelectedTypesOverlapOnAutoDownload(posterSets)
      ? [
          {
            key: "overlap",
            icon: AlertTriangle,
            tone: "amber" as const,
            label: "More than one set downloads the same image types with Auto Download on",
          },
        ]
      : []),
  ];
};

const SavedSetsCard: React.FC<{
  savedSet: DBSavedItem;
  onUpdate: () => void;
  handleRecheckItem: (title: string, item: DBSavedItem) => void;
  handleRedownloadItem: (item: DBSavedItem) => void;
  bulkEditMode: boolean;
  bulkEditSelectedItems: Set<string>;
  setBulkEditSelectedItems: React.Dispatch<React.SetStateAction<Set<string>>>;
}> = ({
  savedSet,
  onUpdate,
  handleRecheckItem,
  handleRedownloadItem,
  bulkEditMode,
  bulkEditSelectedItems,
  setBulkEditSelectedItems,
}) => {
  // Normalize poster_sets so we never crash on undefined
  const posterSets = useMemo(() => savedSet.poster_sets ?? [], [savedSet.poster_sets]);
  const normalizedSavedSet = useMemo(() => ({ ...savedSet, poster_sets: posterSets }), [savedSet, posterSets]);

  // Initialize edit state from the poster sets array.
  const [editSets, setEditSets] = useState(() =>
    posterSets.map((set) => ({
      ...set,
      previousDateUpdated: set.date_updated,
    }))
  );

  const [refreshedSets, setRefreshedSets] = useState<SetRef[]>([]);
  const [refreshedIncludedItems, setRefreshedIncludedItems] = useState<{ [tmdb_id: string]: IncludedItem }>({});

  // State to track Modal visibility
  const [isEditModalOpen, setIsEditModalOpen] = useState(false);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState(false);

  // State to track any error messages during updates.
  const [updateError, setUpdateError] = useState<APIResponse<unknown> | null>(null);

  // State to prevent multiple simultaneous operations.
  const [isMounted, setIsMounted] = useState(false);

  // Access global stores
  const { setMediaItem } = useMediaStore();
  const autoUpgradeSets = useUserPreferencesStore((state) => state.autoUpgradeSets);

  // State to track if we are currently refreshing poster sets
  const [isRefreshing, setIsRefreshing] = useState(false);

  // Check if all sets are marked for deletion
  const allToDelete = editSets.every((set) => set.to_delete);

  const mediaItem = normalizedSavedSet.media_item;
  const itemKey = `${mediaItem.tmdb_id}|||${mediaItem.library_title}`;
  const isSelected = bulkEditSelectedItems.has(itemKey);

  // When a set of the item was last downloaded
  const latestDownload = useMemo(() => {
    const latest = posterSets.reduce<number>((max, ps) => {
      const t = ps.last_downloaded ? new Date(ps.last_downloaded).getTime() : 0;
      return Math.max(max, Number.isFinite(t) ? t : 0);
    }, 0);
    return latest ? new Date(latest).toISOString() : "";
  }, [posterSets]);

  const types = selectedTypesList(posterSets.map((set) => set.selected_types));

  return (
    <ItemCard
      poster={<AssetImage image={mediaItem} imageType="item" className="w-full" frame={false} />}
      title={mediaItem.title}
      titleHref="/media-item/"
      onTitleClick={() => setMediaItem(mediaItem)}
      details={[mediaItem.year ? String(mediaItem.year) : "", mediaItem.library_title, mediaItem.edition ?? ""].filter(
        Boolean
      )}
      selected={isSelected}
      overlay={
        isRefreshing ? (
          <span className="flex items-center gap-2">
            <Loader className="h-6 w-6 animate-spin text-primary" />
            Refreshing sets...
          </span>
        ) : undefined
      }
      onSelect={
        bulkEditMode
          ? () =>
              setBulkEditSelectedItems((prev) => {
                const next = new Set(prev);
                if (next.has(itemKey)) next.delete(itemKey);
                else next.add(itemKey);
                return next;
              })
          : undefined
      }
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
            <DropdownMenuItem
              className="cursor-pointer"
              onClick={async () => {
                await refreshPosterSet({
                  editSets,
                  setEditSets,
                  savedSet: normalizedSavedSet,
                  setIsRefreshing,
                  setUpdateError,
                  setRefreshedSets,
                  setRefreshedIncludedItems,
                });
                setIsEditModalOpen(true);
              }}
            >
              <Edit className="ml-2" />
              {isRefreshing ? "Refreshing..." : "Edit"}
            </DropdownMenuItem>

            {posterSets.some((set) => set.auto_download || normalizedSavedSet.media_item.type === "movie") && (
              <DropdownMenuItem
                className="cursor-pointer"
                onClick={() => {
                  handleRecheckItem(normalizedSavedSet.media_item.title, normalizedSavedSet);
                }}
              >
                <RefreshCcw className="ml-2" />
                Force Autodownload Recheck
              </DropdownMenuItem>
            )}
            <DropdownMenuItem
              onClick={() => {
                handleRedownloadItem(normalizedSavedSet);
                toast.success("Redownload triggered", {
                  description: "The item has been queued for redownload. Check the download queue page for progress.",
                });
              }}
              className="cursor-pointer"
            >
              <DownloadCloudIcon className="ml-2" />
              Redownload
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => upgradeSavedItem(normalizedSavedSet)} className="cursor-pointer">
              <ArrowBigUpDash className="ml-2" />
              Upgrade to Favorite Creators
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => setIsDeleteModalOpen(true)} className="text-destructive cursor-pointer">
              <Delete className="ml-2" />
              Delete
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      }
      icons={savedSetIcons(posterSets, autoUpgradeSets)}
      sets={posterSets.map((set) => ({
        key: set.id,
        creator: set.user_created,
        setID: set.id,
        title: set.title,
        href: setPageHref({
          id: set.id,
          type: set.type,
          libraryTitle: mediaItem.library_title,
          tmdbID: mediaItem.tmdb_id,
          edition: mediaItem.edition,
        }),
      }))}
      info={[latestDownload ? `Downloaded ${formatDateAndTime(latestDownload)}` : "Never downloaded"]}
      types={types}
    >
      <SavedSetEditModal
        open={isEditModalOpen}
        onClose={() =>
          onCloseSavedSetsEditDeleteModals({
            setIsEditModalOpen,
            setIsDeleteModalOpen,
            setUpdateError,
            setIsMounted,
          })
        }
        editSets={editSets}
        setEditSets={setEditSets}
        savedSet={normalizedSavedSet}
        allToDelete={allToDelete}
        updateError={updateError}
        refreshedSets={refreshedSets}
        refreshedIncludedItems={refreshedIncludedItems}
        confirmEdit={() =>
          savedSetsConfirmEdit({
            editSets,
            savedSet: normalizedSavedSet,
            onUpdate,
            isMounted,
            setIsMounted,
            setUpdateError,
            setIsEditModalOpen,
            setIsDeleteModalOpen,
            allToDelete,
          })
        }
      />

      <SavedSetDeleteModal
        open={isDeleteModalOpen}
        onClose={() =>
          onCloseSavedSetsEditDeleteModals({
            setIsEditModalOpen,
            setIsDeleteModalOpen,
            setUpdateError,
            setIsMounted,
          })
        }
        title={normalizedSavedSet.media_item.title}
        confirmDelete={() =>
          savedSetsConfirmDelete({
            savedSet: normalizedSavedSet,
            onUpdate,
            isMounted,
            setIsMounted,
            setUpdateError,
            setIsDeleteModalOpen,
          })
        }
      />
    </ItemCard>
  );
};

export default SavedSetsCard;
