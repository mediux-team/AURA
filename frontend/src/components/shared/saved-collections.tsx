import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { makePlural } from "@/helper/make_plural";
import {
  BulkEditSavedCollections,
  DeleteSavedCollection,
  DeleteSavedCollections,
  GetSavedCollections,
  SetSavedCollectionAutoDownload,
} from "@/services/database/saved-collections";
import type {
  CollectionsBulkAction,
  CollectionsBulkResult,
  SavedCollection,
} from "@/services/database/saved-collections";
import {
  ArrowBigUpDash,
  CloudCheck,
  CloudDownload,
  CloudOff,
  Delete,
  FileText,
  LayoutGrid,
  MoreHorizontal,
  RefreshCcw,
  RefreshCwOff,
  Trash2,
} from "lucide-react";
import { toast } from "sonner";

import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { AssetImage } from "@/components/shared/asset-image";
import { CustomPagination } from "@/components/shared/custom-pagination";
import {
  ConfirmDestructiveDialog,
  ConfirmDestructiveDialogActionButton,
} from "@/components/shared/dialog-destructive-action";
import { ErrorMessage } from "@/components/shared/error-message";
import { FilterSavedCollections } from "@/components/shared/filter-saved-collections";
import { ITEM_CARD_GRID, ItemCard } from "@/components/shared/item-card";
import { RefreshButton } from "@/components/shared/refresh-button";
import { ResponsiveGrid } from "@/components/shared/responsive-grid";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";

import { cn } from "@/lib/cn";
import { useCollectionStore } from "@/lib/stores/global-store-collection-store";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useTask } from "@/lib/stores/global-store-tasks";
import { useSavedCollectionsPageStore } from "@/lib/stores/page-store-saved-collections";

import { searchItems } from "@/hooks/search-query";
import { useRefreshing } from "@/hooks/use-refreshing";

import type { APIResponse } from "@/types/api/api-response";
import type { ImageFile } from "@/types/media-and-posters/sets";
import type { BackgroundTask } from "@/types/tasks";

const IMAGE_LABELS: Record<string, string> = {
  collection_poster: "Poster",
  collection_backdrop: "Backdrop",
};

const sameCollection = (a: SavedCollection, b: SavedCollection) =>
  a.library_title === b.library_title && a.collection_title === b.collection_title;

// The Bulk Edit actions, grouped like the Saved Sets tab ones
const BULK_ACTION_GROUPS: { group: string; actions: { value: CollectionsBulkAction | "delete"; label: string }[] }[] = [
  {
    group: "Autodownload",
    actions: [
      { value: "recheck", label: "Force Autodownload Recheck" },
      { value: "auto_download_on", label: "Enable Autodownload" },
      { value: "auto_download_off", label: "Disable Autodownload" },
    ],
  },
  {
    group: "Downloads",
    actions: [
      { value: "redownload", label: "Force Redownload" },
      { value: "upgrade", label: "Upgrade to Favorite Creators" },
    ],
  },
  {
    group: "Media Server",
    actions: [{ value: "update_overview", label: "Update Collection Overview" }],
  },
  {
    group: "Danger Zone",
    actions: [{ value: "delete", label: "Delete Selected Collections" }],
  },
];

// The run button's icon for each action
const BULK_ACTION_ICONS: Record<CollectionsBulkAction, typeof RefreshCcw> = {
  recheck: RefreshCcw,
  auto_download_on: CloudCheck,
  auto_download_off: CloudOff,
  redownload: CloudDownload,
  upgrade: ArrowBigUpDash,
  update_overview: FileText,
};

const keyOf = (c: SavedCollection) => `${c.library_title}|${c.collection_title}`;

// SavedCollections lists the saved collections, a collection's poster and backdrop saved from its collection sets
export function SavedCollections() {
  const [collections, setCollections] = useState<SavedCollection[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<APIResponse<unknown> | null>(null);

  // false when the collections couldn't be loaded
  const load = useCallback(async () => {
    const response = await GetSavedCollections();
    if (response.status === "error") {
      setError(response);
    } else {
      setError(null);
      setCollections(response.data?.collections ?? []);
    }
    setLoading(false);
    return response.status !== "error";
  }, []);

  // A refresh keeps the page showing, with its progress at the top
  const [refreshing, handleRefresh] = useRefreshing(load, {
    title: "Loading saved collections",
    doneTitle: "Saved collections loaded",
    errorTitle: "Could not load saved collections",
    detail: "From the database",
  });

  useEffect(() => {
    void load();
  }, [load]);

  const setAutoDownload = async (collection: SavedCollection, on: boolean) => {
    const response = await SetSavedCollectionAutoDownload(collection, on);
    if (response.status === "error") {
      toast.error(response.error?.message || "Couldn't change Auto Download");
      return;
    }
    toast.success(`Auto Download is ${on ? "on" : "off"} for "${collection.collection_title}"`);
    setCollections((current) => current.map((c) => (sameCollection(c, collection) ? { ...c, auto_download: on } : c)));
  };

  const remove = async (collection: SavedCollection) => {
    const response = await DeleteSavedCollection(collection);
    if (response.status === "error") {
      toast.error(response.error?.message || "Couldn't delete the saved collection");
      return;
    }
    toast.success(`Deleted "${collection.collection_title}" from your saved collections`);
    setCollections((current) => current.filter((c) => !sameCollection(c, collection)));
  };

  // Bulk Edit picks collections to delete at once
  const [bulkEditMode, setBulkEditMode] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const toggleBulkEdit = () => {
    setSelected(new Set());
    setBulkAction("");
    setBulkEditMode(!bulkEditMode);
  };
  const toggleSelected = (collection: SavedCollection) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(keyOf(collection))) next.delete(keyOf(collection));
      else next.add(keyOf(collection));
      return next;
    });
  const removeSelected = async () => {
    const picked = collections.filter((c) => selected.has(keyOf(c)));
    const response = await DeleteSavedCollections(picked);
    if (response.status === "error") {
      toast.error(response.error?.message || "Couldn't delete the saved collections");
      return;
    }
    toast.success(`Deleted ${picked.length} saved ${makePlural(picked.length, "collection")}`);
    setCollections((current) => current.filter((c) => !selected.has(keyOf(c))));
    setSelected(new Set());
    setBulkEditMode(false);
  };

  // The Bulk Edit action running on the server. Once it finishes, the collections are loaded again.
  const [bulkAction, setBulkAction] = useState<CollectionsBulkAction | "delete" | "">("");
  const [bulkTaskID, setBulkTaskID] = useState<string | null>(null);
  const bulkTask = useTask(bulkTaskID) as BackgroundTask<CollectionsBulkResult> | undefined;
  useEffect(() => {
    if (!bulkTask || bulkTask.running) return;
    const action = bulkTask.result?.action;
    if (action === "auto_download_on" || action === "auto_download_off") setSelected(new Set());
    setBulkTaskID(null);
    void load();
  }, [bulkTask, load]);
  const runBulkAction = async (
    action: CollectionsBulkAction,
    picked: SavedCollection[] = collections.filter((c) => selected.has(keyOf(c)))
  ) => {
    if (bulkTask?.running) {
      toast.warning("Wait for the last action to finish");
      return;
    }
    const response = await BulkEditSavedCollections(action, picked);
    if (response.status === "error" || !response.data) {
      toast.error(response.error?.message || "Could not start the Bulk Edit action");
      return;
    }
    setBulkTaskID(response.data.task.id);
  };

  const { searchQuery } = useSearchQueryStore();
  const {
    sortOption,
    sortOrder,
    currentPage,
    setCurrentPage,
    itemsPerPage,
    filteredLibraries,
    filteredTypes,
    filterAutoDownload,
    filterOnServer,
    filteredCreators,
  } = useSavedCollectionsPageStore();

  // A new search goes back to the first page
  const previousSearch = useRef(searchQuery);
  useEffect(() => {
    if (searchQuery === previousSearch.current) return;
    previousSearch.current = searchQuery;
    setCurrentPage(1);
  }, [searchQuery, setCurrentPage]);

  const libraries = useMemo(() => [...new Set(collections.map((c) => c.library_title))], [collections]);
  const creators = useMemo(
    () => [...new Set(collections.flatMap((c) => c.images.map((image) => image.set_creator)).filter(Boolean))],
    [collections]
  );

  // The collections after the filters and search, sorted
  const shown = useMemo(() => {
    const filtered = collections.filter(
      (c) =>
        (filteredLibraries.length === 0 || filteredLibraries.includes(c.library_title)) &&
        (filteredTypes.length === 0 || c.images.some((image) => filteredTypes.includes(image.image_type))) &&
        (filterAutoDownload === "" || c.auto_download === (filterAutoDownload === "on")) &&
        (filterOnServer === "" || !!c.collection === (filterOnServer === "true")) &&
        (filteredCreators.length === 0 || c.images.some((image) => filteredCreators.includes(image.set_creator)))
    );
    const searched = searchItems(filtered, searchQuery, {
      getTitle: (c) => c.collection_title,
      getLibraryTitle: (c) => c.library_title,
      getID: (c) => c.collection?.rating_key ?? c.collection_tmdb_id,
    });
    const byTitle = (a: SavedCollection, b: SavedCollection) => a.collection_title.localeCompare(b.collection_title);
    const compare = (a: SavedCollection, b: SavedCollection) => {
      if (sortOption === "title") return byTitle(a, b);
      if (sortOption === "library") return a.library_title.localeCompare(b.library_title) || byTitle(a, b);
      return new Date(a.last_downloaded).getTime() - new Date(b.last_downloaded).getTime() || byTitle(a, b);
    };
    return [...searched].sort((a, b) => (sortOrder === "desc" ? compare(b, a) : compare(a, b)));
  }, [
    collections,
    searchQuery,
    sortOption,
    sortOrder,
    filteredLibraries,
    filteredTypes,
    filterAutoDownload,
    filterOnServer,
    filteredCreators,
  ]);

  const totalPages = Math.max(1, Math.ceil(shown.length / itemsPerPage));
  const page = Math.min(currentPage, totalPages);
  const paginated = shown.slice((page - 1) * itemsPerPage, page * itemsPerPage);

  if (error) return <ErrorMessage error={error} />;
  if (loading) return null;
  if (collections.length === 0) {
    return (
      <div className="mx-auto mt-10 flex max-w-md flex-col items-center gap-2 text-center">
        <LayoutGrid className="h-10 w-10 text-muted-foreground" />
        <p className="text-lg font-medium">No saved collections yet</p>
        <p className="text-sm text-muted-foreground">
          Download a collection set&apos;s poster or backdrop, and the collection will appear here.
        </p>
        <RefreshButton onClick={() => void handleRefresh()} refreshing={refreshing} />
      </div>
    );
  }

  return (
    <>
      <div className="mb-2 flex w-full items-center justify-between gap-2">
        <FilterSavedCollections libraries={libraries} creators={creators} />
        <Button
          variant={bulkEditMode ? "destructive" : "secondary"}
          onClick={toggleBulkEdit}
          className={cn(
            "flex cursor-pointer items-center gap-1 text-xs sm:text-sm",
            bulkEditMode ? "border-red-600" : "border border-1 border-yellow-500 hover:bg-yellow-800"
          )}
        >
          {bulkEditMode ? "Cancel Bulk Edit" : "Bulk Edit"}
        </Button>
      </div>
      <Separator className="my-4 mt-0 w-full" />

      {/* Selects the collections on this page, picks on other pages are kept */}
      {bulkEditMode && paginated.length > 0 && (
        <div className="mb-4 flex items-center">
          <Checkbox
            className="mr-2"
            checked={paginated.every((c) => selected.has(keyOf(c)))}
            onCheckedChange={(checked) =>
              setSelected((prev) => {
                const next = new Set(prev);
                for (const c of paginated) {
                  if (checked) next.add(keyOf(c));
                  else next.delete(keyOf(c));
                }
                return next;
              })
            }
          />
          <Label className="ml-1">Select All on Page</Label>
        </div>
      )}

      {shown.length === 0 ? (
        <p className="mt-6 text-center text-muted-foreground">
          No saved collections{searchQuery ? ` matching "${searchQuery}"` : ""} with these filters
        </p>
      ) : (
        <ResponsiveGrid size="regular" className={ITEM_CARD_GRID}>
          {paginated.map((collection) => (
            <SavedCollectionCard
              key={`${collection.library_title}|${collection.collection_title}`}
              collection={collection}
              setAutoDownload={setAutoDownload}
              runAction={(action) => void runBulkAction(action, [collection])}
              remove={remove}
              selected={bulkEditMode ? selected.has(keyOf(collection)) : undefined}
              onSelect={bulkEditMode ? () => toggleSelected(collection) : undefined}
            />
          ))}
        </ResponsiveGrid>
      )}

      <CustomPagination
        currentPage={page}
        totalPages={totalPages}
        setCurrentPage={setCurrentPage}
        scrollToTop={true}
        filterItemsLength={shown.length}
        itemsPerPage={itemsPerPage}
      />

      {/* Refresh Button */}
      <RefreshButton onClick={() => void handleRefresh()} refreshing={refreshing} />

      {/* Bulk Edit: the picked collections are deleted together */}
      {bulkEditMode && (
        <div className="pointer-events-none sticky bottom-4 z-101 mt-2 flex w-full justify-center">
          <div className="pointer-events-auto flex items-center gap-2 rounded-full border bg-background/95 px-2 py-1.5 shadow-lg backdrop-blur-md">
            <Badge variant="secondary" className="shrink-0 rounded-full px-2.5 py-1 text-xs font-medium tabular-nums">
              {selected.size} selected
            </Badge>
            <Separator orientation="vertical" className="h-5" />
            <Select value={bulkAction} onValueChange={(value) => setBulkAction(value as typeof bulkAction)}>
              <SelectTrigger className="h-8 w-auto min-w-[150px] rounded-full border-0 text-xs shadow-none focus-visible:ring-1">
                <SelectValue placeholder="Choose an action" />
              </SelectTrigger>
              <SelectContent className="z-102">
                {BULK_ACTION_GROUPS.map((group, index) => (
                  <React.Fragment key={group.group}>
                    {index > 0 && <SelectSeparator />}
                    <SelectGroup>
                      <SelectLabel>{group.group}</SelectLabel>
                      {group.actions.map((action) => (
                        <SelectItem key={action.value} value={action.value}>
                          {action.label}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </React.Fragment>
                ))}
              </SelectContent>
            </Select>
            {bulkAction && bulkAction !== "delete" && (
              <Button
                size="icon"
                className="h-8 w-8 shrink-0 cursor-pointer rounded-full"
                disabled={selected.size === 0 || !!bulkTask?.running}
                onClick={() => void runBulkAction(bulkAction)}
              >
                {React.createElement(BULK_ACTION_ICONS[bulkAction], { className: "h-4 w-4" })}
              </Button>
            )}
            {bulkAction === "delete" && (
              <ConfirmDestructiveDialogActionButton
                onConfirm={removeSelected}
                title="Delete the saved collections?"
                description={`You are about to delete ${selected.size} saved ${makePlural(selected.size, "collection")}. Their images stay on your media server, but aura stops keeping them up to date. This can't be undone.`}
                confirmText={`Yes, delete ${selected.size} ${makePlural(selected.size, "collection")}`}
                cancelText="Cancel"
                variant="destructive"
                disabled={selected.size === 0}
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full p-0 text-white"
              >
                <Trash2 className="h-4 w-4" />
              </ConfirmDestructiveDialogActionButton>
            )}
          </div>
        </div>
      )}
    </>
  );
}

// SavedCollectionCard is a saved collection, laid out like the Saved Sets cards
function SavedCollectionCard({
  collection,
  setAutoDownload,
  runAction,
  remove,
  selected,
  onSelect,
}: {
  collection: SavedCollection;
  setAutoDownload: (collection: SavedCollection, on: boolean) => Promise<void>;
  runAction: (action: "recheck" | "redownload" | "upgrade") => void;
  remove: (collection: SavedCollection) => Promise<void>;
  selected?: boolean;
  onSelect?: () => void; // Set in Bulk Edit
}) {
  const [isDeleteOpen, setIsDeleteOpen] = useState(false);
  const { setCollectionItem } = useCollectionStore();
  const server = collection.collection;

  // The media server's poster, or the saved MediUX poster when the collection isn't found
  const savedPoster = collection.images.find((image) => image.image_type === "collection_poster" && image.image_id);
  const poster = server ? (
    <AssetImage image={server} imageType="collection" className="w-full" frame={false} />
  ) : (
    <AssetImage
      image={{ id: savedPoster?.image_id ?? "", modified: savedPoster?.last_downloaded } as ImageFile}
      imageType="mediux"
      className="w-full"
      frame={false}
    />
  );

  // Each set once, with the images it gave
  const sets = collection.images.reduce<{ setID: string; creator: string; title: string; types: string[] }[]>(
    (list, image) => {
      const found = list.find((set) => set.setID === image.set_id);
      if (found) found.types.push(IMAGE_LABELS[image.image_type]);
      else
        list.push({
          setID: image.set_id,
          creator: image.set_creator,
          title: image.set_title,
          types: [IMAGE_LABELS[image.image_type]],
        });
      return list;
    },
    []
  );

  return (
    <ItemCard
      poster={poster}
      title={collection.collection_title}
      selected={selected}
      onSelect={onSelect}
      titleHref={server ? "/collection-item/" : undefined}
      onTitleClick={server ? () => setCollectionItem({ ...server, media_items: server.media_items ?? [] }) : undefined}
      details={[
        server ? `${server.child_count} ${makePlural(server.child_count, "movie")}` : "",
        collection.library_title,
      ].filter(Boolean)}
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
              onClick={() => void setAutoDownload(collection, !collection.auto_download)}
            >
              {collection.auto_download ? <RefreshCwOff className="ml-2" /> : <RefreshCcw className="ml-2" />}
              {collection.auto_download ? "Turn Auto Download Off" : "Turn Auto Download On"}
            </DropdownMenuItem>
            <DropdownMenuItem className="cursor-pointer" onClick={() => runAction("recheck")}>
              <RefreshCcw className="ml-2" />
              Force Autodownload Recheck
            </DropdownMenuItem>
            <DropdownMenuItem className="cursor-pointer" onClick={() => runAction("redownload")}>
              <CloudDownload className="ml-2" />
              Force Redownload
            </DropdownMenuItem>
            <DropdownMenuItem className="cursor-pointer" onClick={() => runAction("upgrade")}>
              <ArrowBigUpDash className="ml-2" />
              Upgrade to Favorite Creators
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => setIsDeleteOpen(true)} className="text-destructive cursor-pointer">
              <Delete className="ml-2" />
              Delete
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      }
      icons={[
        collection.auto_download
          ? {
              key: "auto-download",
              icon: RefreshCcw,
              tone: "green",
              label: "Auto Download is on, the collection is checked for new images on your Auto Download schedule",
            }
          : {
              key: "auto-download",
              icon: RefreshCwOff,
              tone: "muted",
              label: "Auto Download is off, turn it on from the menu",
            },
      ]}
      sets={sets.map((set) => ({
        key: set.setID,
        creator: set.creator,
        setID: set.setID,
        title: `${set.title} (${set.types.join(", ")})`,
      }))}
      info={[`Downloaded ${formatDateAndTime(collection.last_downloaded)}`]}
      types={collection.images.map((image) => IMAGE_LABELS[image.image_type])}
    >
      <ConfirmDestructiveDialog
        open={isDeleteOpen}
        onOpenChange={setIsDeleteOpen}
        onConfirm={() => remove(collection)}
        title={`Delete "${collection.collection_title}"?`}
        description="Its images stay on your media server, but aura stops keeping them up to date."
        confirmText="Delete"
      />
    </ItemCard>
  );
}
