import { CollectionSetCard } from "@/app/collection-item/collection-set-card";
import type { CollectionItem } from "@/app/collections/page";
import { compareDownloadCount } from "@/helper/compare-download-count";
import { makePlural } from "@/helper/make_plural";
import { ReturnErrorMessage } from "@/services/api-error-return";
import type { ItemPageLink } from "@/services/mediaserver/get-media-item-details";
import { GetAllCollectionChildrenItems } from "@/services/mediaserver/get-movie-collection-children-items";
import {
  ArrowDownAZ,
  ArrowDownZA,
  CalendarArrowDown,
  CalendarArrowUp,
  ChartBarDecreasing,
  ChartBarIncreasing,
} from "lucide-react";

import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router";

import { CollectionItemDetails } from "@/components/shared/collection-item-details";
import { DimmedBackground } from "@/components/shared/dimmed_backdrop";
import { ErrorMessage } from "@/components/shared/error-message";
import { CollectionItemFilter } from "@/components/shared/filter-collection-item-sets";
import Loader from "@/components/shared/loader";
import { NoSetsMessage } from "@/components/shared/no-sets-message";
import { PopoverHelp } from "@/components/shared/popover-help";
import { ResponsiveGrid } from "@/components/shared/responsive-grid";
import { SortControl } from "@/components/shared/select-sort";
import { Button } from "@/components/ui/button";

import { cn } from "@/lib/cn";
import { log } from "@/lib/logger";
import { useCollectionStore } from "@/lib/stores/global-store-collection-store";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";
import { useCollectionItemPageStore } from "@/lib/stores/page-store-collection-item";
import { useCollectionsPageStore } from "@/lib/stores/page-store-collections";

import { usePinned } from "@/hooks/use-pinned";

import type { APIResponse } from "@/types/api/api-response";
import type { CollectionItemSetRef } from "@/types/media-and-posters/sets";
import type { MediuxCreatorInfo } from "@/types/mediux/mediux-creator-follow-hide";

export default function CollectionItemPage() {
  const navigate = useNavigate();
  const isMounted = useRef(false);

  // Partial Collection Item from Store
  const partialCollectionItem = useCollectionStore((state) => state.collectionItem);

  // Main Collection Item State
  const [collectionItem, setCollectionItem] = useState<CollectionItem | null>(null);
  const [collectionItemSets, setCollectionItemSets] = useState<CollectionItemSetRef[]>([]);
  const [filteredCollectionItemSets, setFilteredCollectionItemSets] = useState<CollectionItemSetRef[]>([]);

  // Followed and Hidden Creators
  const [hiddenCreators, setHiddenCreators] = useState<MediuxCreatorInfo[]>([]);

  // Loading States
  const [responseLoading, setResponseLoading] = useState<boolean>(true);
  const [loadingMessage, setLoadingMessage] = useState("Loading...");
  const isLoading = useMemo(() => {
    return responseLoading;
  }, [responseLoading]);

  // Error States
  const [hasError, setHasError] = useState(false);
  const [error, setError] = useState<APIResponse<unknown> | null>(null);
  // MediUX has no sets for the collection, which isn't an error. The TMDB collection is for its MediUX page.
  const [noSets, setNoSets] = useState(false);
  const [collectionTMDBID, setCollectionTMDBID] = useState("");
  const [itemPageLinks, setItemPageLinks] = useState<ItemPageLink[]>([]);

  // Image Version State (for forcing image reloads)
  const imageVersion = useState(Date.now());

  // Double clicking the set count shows or hides each set's download count
  const [showDownloadCounts, setShowDownloadCounts] = useState(false);

  // The toolbar looks different once it's pinned under the navbar
  const toolbarRef = useRef<HTMLDivElement>(null);
  const toolbarPinned = usePinned(toolbarRef);

  // UI States from Store
  const { sortOrder, setSortOrder, sortOption, setSortOption, showHiddenCreators, setShowHiddenCreators } =
    useCollectionItemPageStore();

  const favoriteCreators = useUserPreferencesStore((state) => state.favoriteCreators);

  // Collections Page Store (for adjacent items)
  const { setNextCollectionItem, setPreviousCollectionItem, getAdjacentCollectionItem } = useCollectionsPageStore();

  // Set the default sort order and option on mount
  useEffect(() => {
    if (sortOption !== "dateUpdated" && sortOption !== "creator" && sortOption !== "downloadCount") {
      setSortOption("dateUpdated");
      setSortOrder("desc");
    }
  }, [setSortOption, setSortOrder, sortOption]);

  // 1. If no partial collection item, show error and stop further effects
  useEffect(() => {
    if (!isMounted.current) {
      isMounted.current = true;
      return;
    }
    if (!partialCollectionItem) {
      setHasError(true);
      setError(ReturnErrorMessage("No media item selected. Please go back and select a media item."));
      setResponseLoading(false);
      return;
    }
    // If we have a partialCollectionItem, reset state for new load
    setCollectionItem(null);
    setResponseLoading(true);
    setHasError(false);
    setError(null);
    setNoSets(false);
    setCollectionTMDBID("");
    setItemPageLinks([]);
  }, [partialCollectionItem]);

  // 2. Fetch full collection item details when partialCollectionItem is ready
  useEffect(() => {
    if (!partialCollectionItem) return;

    setError(null);
    const fetchFullCollectionItem = async () => {
      try {
        setResponseLoading(true);
        setLoadingMessage(`Loading Collection Item: ${partialCollectionItem.title}`);
        log(
          "INFO",
          "Collection Item Page",
          "Fetch",
          `Fetching full collection item for: ${partialCollectionItem.title} (${partialCollectionItem.rating_key})`
        );

        const resp = await GetAllCollectionChildrenItems(partialCollectionItem);
        if (resp.status === "error") {
          setError(resp);
          setHasError(true);
          setResponseLoading(false);
          return;
        }

        if (!resp.data) {
          setError(ReturnErrorMessage("No collection item data returned from server."));
          setHasError(true);
          setResponseLoading(false);
          return;
        }

        const errorResponse = resp.error || null;
        const collectionItem = resp.data.collection_item || null;
        const collectionItemSets = resp.data.sets || [];
        const followHide = resp.data.followed_hidden_creators || null;

        log("INFO", "Collection Item Page", "Fetch", "Collection Item Response", { collectionItem });
        log("INFO", "Collection Item Page", "Fetch", "Collection Sets Response", { collectionItemSets });
        log("INFO", "Collection Item Page", "Fetch", "Followed and Hidden Creators Response", { followHide });
        log("INFO", "Collection Item Page", "Fetch", `Error Response`, { errorResponse });

        setCollectionItem(collectionItem);
        setCollectionTMDBID(resp.data.collection_tmdb_id || "");
        setItemPageLinks(resp.data.item_page_links ?? []);

        // Check if collectionItemSets is an array
        if (collectionItemSets && Array.isArray(collectionItemSets) && collectionItemSets.length > 0) {
          setCollectionItemSets(collectionItemSets);
        } else if (!errorResponse) {
          setCollectionItemSets([]);
          setNoSets(true);
        } else {
          setCollectionItemSets([]);
          setResponseLoading(false);
          setHasError(true);
          setError({
            status: "error",
            error: {
              message: errorResponse?.message || `No collection sets found for '${partialCollectionItem.title}'`,
              help: errorResponse?.help || "",
              detail: errorResponse?.detail ?? undefined,
              function: errorResponse?.function || "Unknown",
              line_number: errorResponse?.line_number || 0,
            },
          });
        }

        if (followHide && Array.isArray(followHide)) {
          for (const info of followHide) {
            if (info.hide) setHiddenCreators((prev) => [...prev, info]);
          }
        } else {
          setHiddenCreators([]);
        }

        setResponseLoading(false);
      } catch (error) {
        log("ERROR", "Collection Item Page", "Fetch", "Exception while fetching collection item", error);
        setError(ReturnErrorMessage<unknown>(error));
        setHasError(true);
        setResponseLoading(false);
      } finally {
        setResponseLoading(false);
      }
    };

    fetchFullCollectionItem();
  }, [partialCollectionItem]);

  // 3. Filtering Logic
  useEffect(() => {
    if (hasError) return; // Stop if there is an error
    if (responseLoading) return; // Stop if still loading
    if (!collectionItem) return; // Stop if no collection item
    if (collectionItemSets.length === 0) return; // Stop if no sets

    log(
      "INFO",
      "Collection Item Page",
      "Filter",
      `Applying filters: sortOption=${sortOption}, sortOrder=${sortOrder}, showHiddenCreators=${showHiddenCreators}`
    );

    const filtered = collectionItemSets.filter((set) => {
      if (showHiddenCreators) return true;
      const isHidden = hiddenCreators.some((hide) => hide.username === set.creator);
      return !isHidden;
    });

    // A favorite creator's place, everyone else after them
    const favoriteRank = (creator: string) => {
      const rank = favoriteCreators.findIndex((name) => name.toLowerCase() === creator.toLowerCase());
      return rank === -1 ? favoriteCreators.length : rank;
    };
    const updatedAt = (set: CollectionItemSetRef) => new Date(set.date_updated || set.date_created || "").getTime();
    const isSaved = (set: CollectionItemSetRef) => (set.saved_collection_types?.length ?? 0) > 0;
    // The sort option alone, 0 when it's a tie
    const bySortOption = (a: CollectionItemSetRef, b: CollectionItemSetRef) => {
      switch (sortOption) {
        case "creator":
          return sortOrder === "asc" ? a.creator.localeCompare(b.creator) : b.creator.localeCompare(a.creator);
        case "dateUpdated":
          return sortOrder === "asc" ? updatedAt(a) - updatedAt(b) : updatedAt(b) - updatedAt(a);
        case "downloadCount":
          return compareDownloadCount(a.download_count, b.download_count, sortOrder);
      }
      return 0;
    };
    // Saved sets, then favorite creators by rank, then the sort option, then newest
    filtered.sort(
      (a, b) =>
        Number(isSaved(b)) - Number(isSaved(a)) ||
        favoriteRank(a.creator) - favoriteRank(b.creator) ||
        bySortOption(a, b) ||
        updatedAt(b) - updatedAt(a)
    );
    log("INFO", "Collection Item Page", "Filter", "Filtered Collection Item Sets", { filtered });
    setFilteredCollectionItemSets(filtered);
  }, [
    hasError,
    responseLoading,
    collectionItem,
    collectionItemSets,
    sortOption,
    sortOrder,
    showHiddenCreators,
    hiddenCreators,
    favoriteCreators,
  ]);

  // 4. Compute hiddenCount based on filtering
  const hiddenCount = useMemo(() => {
    if (!collectionItemSets || collectionItemSets.length === 0) return 0;
    if (!hiddenCreators || hiddenCreators.length === 0) return 0;
    const uniqueHiddenCreators = new Set<string>();
    collectionItemSets.forEach((set) => {
      const isHidden = hiddenCreators.some((hide) => hide.username === set.creator);
      if (isHidden) {
        uniqueHiddenCreators.add(set.creator);
      }
    });
    return uniqueHiddenCreators.size;
  }, [collectionItemSets, hiddenCreators]);

  // 5. Compute adjacent items when collectionItem changes
  useEffect(() => {
    if (!collectionItem) return;
    if (!collectionItem?.rating_key) return;
    setNextCollectionItem(getAdjacentCollectionItem(collectionItem.rating_key, "next"));
    setPreviousCollectionItem(getAdjacentCollectionItem(collectionItem.rating_key, "previous"));
  }, [getAdjacentCollectionItem, collectionItem, setNextCollectionItem, setPreviousCollectionItem]);

  const handleShowHiddenCreators = () => {
    setShowHiddenCreators(!showHiddenCreators);
  };

  // Calculate number of active filters
  const numberOfActiveFilters = useMemo(() => {
    let count = 0;
    if (!showHiddenCreators) count++;

    return count;
  }, [showHiddenCreators]);

  if (!partialCollectionItem && !collectionItem && hasError) {
    return (
      <div className="flex flex-col items-center">
        <ErrorMessage error={error} />
        <Button
          className="mt-4"
          variant="secondary"
          onClick={() => {
            navigate("/collections");
          }}
        >
          Go to Collections
        </Button>
      </div>
    );
  }

  if (responseLoading) {
    return (
      <div className={cn("mt-4 flex flex-col items-center", hasError ? "hidden" : "block")}>
        <Loader message={loadingMessage} />
      </div>
    );
  }

  if (!collectionItem && hasError) {
    return (
      <div className="flex flex-col items-center">
        <ErrorMessage error={error} />
        <Button
          className="mt-4"
          variant="secondary"
          onClick={() => {
            navigate("/collections");
          }}
        >
          Go to Collections
        </Button>
      </div>
    );
  }

  return (
    <>
      <DimmedBackground
        backdropURL={`/api/images/media/collection?rating_key=${collectionItem?.rating_key}&image_type=backdrop&cb=${imageVersion}`}
      />

      <div className="p-4 lg:p-6">
        <div className="pb-6">
          {/* Header */}
          <CollectionItemDetails
            collectionItem={collectionItem || partialCollectionItem!}
            collectionTMDBID={collectionTMDBID}
            itemPageLinks={itemPageLinks}
          />

          {/* Loading and Error States */}
          {isLoading && (
            <div className={cn("mt-4 flex flex-col items-center", hasError ? "hidden" : "block")}>
              <Loader message={loadingMessage} />
            </div>
          )}
          {hasError && error && <ErrorMessage error={error} />}
          {!isLoading && !hasError && noSets && collectionItem && (
            <NoSetsMessage title={collectionItem.title} itemType="collection" tmdbID={collectionTMDBID} />
          )}

          {/* Render filtered poster sets */}
          {collectionItemSets && collectionItemSets.length > 0 && collectionItem && (
            <>
              {/* Toolbar, it stays under the navbar while the sets scroll */}
              <div
                ref={toolbarRef}
                className={cn(
                  "sticky top-(--navbar-height) z-30 -mx-4 mt-6 mb-6 border-b px-4 py-3 transition-[background-color,border-color] duration-200 lg:-mx-6 lg:px-6",
                  toolbarPinned ? "border-border/60 bg-background/75 backdrop-blur-xl" : "border-transparent"
                )}
              >
                <div className="flex items-center gap-x-2">
                  {/* Double clicking shows or hides each set's download count */}
                  <h2
                    className="min-w-0 truncate text-lg font-semibold select-none sm:text-xl"
                    onDoubleClick={() => setShowDownloadCounts(!showDownloadCounts)}
                  >
                    {filteredCollectionItemSets && filteredCollectionItemSets.length !== collectionItemSets.length
                      ? `${filteredCollectionItemSets.length} of ${collectionItemSets.length}`
                      : collectionItemSets.length}{" "}
                    {makePlural(collectionItemSets.length, "set")}
                  </h2>
                  {filteredCollectionItemSets && filteredCollectionItemSets.length !== collectionItemSets.length && (
                    <span className="flex shrink-0 items-center text-muted-foreground">
                      <PopoverHelp ariaLabel="help-filters">
                        <p className="mb-2">
                          Some of your {makePlural(collectionItemSets.length, "Collection Set")} are being hidden by{" "}
                          {`${numberOfActiveFilters ? `${numberOfActiveFilters} active ${makePlural(numberOfActiveFilters, "filter")}` : "no filters"}`}
                          .
                        </p>
                        <ul className="list-disc list-inside mb-2">
                          {hiddenCount > 0 && (
                            <li>
                              You have {hiddenCount} {makePlural(hiddenCount, "hidden creator")}.
                            </li>
                          )}
                        </ul>
                        <p>You can adjust your filters using the checkboxes on this page.</p>
                      </PopoverHelp>
                    </span>
                  )}
                  <div className="ml-auto flex shrink-0 items-center gap-2">
                    <SortControl
                      compact
                      options={[
                        {
                          value: "dateUpdated",
                          label: "Date Updated",
                          ascIcon: <CalendarArrowUp />,
                          descIcon: <CalendarArrowDown />,
                          type: "date",
                        },
                        {
                          value: "creator",
                          label: "Creator",
                          ascIcon: <ArrowDownAZ />,
                          descIcon: <ArrowDownZA />,
                          type: "string",
                        },
                        {
                          value: "downloadCount",
                          label: "Download Count",
                          ascIcon: <ChartBarIncreasing />,
                          descIcon: <ChartBarDecreasing />,
                          type: "number" as const,
                        },
                      ]}
                      sortOption={sortOption}
                      sortOrder={sortOrder}
                      setSortOption={setSortOption}
                      setSortOrder={setSortOrder}
                      showLabel={false}
                      className="mb-0"
                    />
                    <CollectionItemFilter
                      hiddenCount={hiddenCount}
                      showHiddenCreators={showHiddenCreators}
                      handleShowHiddenCreators={handleShowHiddenCreators}
                    />
                  </div>
                </div>
              </div>

              {filteredCollectionItemSets &&
                filteredCollectionItemSets.length === 0 &&
                collectionItemSets.length > 0 && (
                  <div className="flex flex-col items-center">
                    <ErrorMessage
                      error={ReturnErrorMessage<string>("All sets are hidden. Check your filters or hidden creators.")}
                    />
                    {!showHiddenCreators && (
                      <Button className="mt-4" variant="secondary" onClick={handleShowHiddenCreators}>
                        Show Hidden Creators
                      </Button>
                    )}
                  </div>
                )}

              <ResponsiveGrid size="regular" className="gap-4">
                {filteredCollectionItemSets.map((set) => (
                  <CollectionSetCard
                    key={set.id}
                    collectionItem={collectionItem}
                    set={set}
                    showDownloadCount={showDownloadCounts}
                  />
                ))}
              </ResponsiveGrid>
            </>
          )}
        </div>
      </div>
    </>
  );
}
