"use client";

import { ReturnErrorMessage } from "@/services/api-error-return";
import { GetSavedCollections } from "@/services/database/saved-collections";
import { GetMovieCollections } from "@/services/mediaserver/get-movie-collections";
import { Sparkles } from "lucide-react";

import { useCallback, useEffect, useRef, useState } from "react";

import { CollectionSuggestionsModal } from "@/components/shared/collection-suggestions-modal";
import { CustomPagination } from "@/components/shared/custom-pagination";
import { ErrorMessage } from "@/components/shared/error-message";
import { FilterCollections } from "@/components/shared/filter-collections";
import Loader from "@/components/shared/loader";
import HomeMediaItemCard, { HOME_CARD_GRID_GAP } from "@/components/shared/media-item-card";
import { RefreshButton } from "@/components/shared/refresh-button";
import { ResponsiveGrid } from "@/components/shared/responsive-grid";
import { Button } from "@/components/ui/button";

import { log } from "@/lib/logger";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useCollectionsPageStore } from "@/lib/stores/page-store-collections";

import { searchItems } from "@/hooks/search-query";
import { useRefreshing } from "@/hooks/use-refreshing";

import type { APIResponse } from "@/types/api/api-response";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

export interface CollectionItem {
  rating_key: string;
  index: string;
  title: string;
  summary?: string;
  child_count: number;
  media_items: MediaItem[];
  library_title?: string;
}

export default function CollectionsPage() {
  const isMounted = useRef(false);

  // -------------------------------
  // States
  // -------------------------------
  // Search
  const { searchQuery } = useSearchQueryStore();
  const prevSearchQuery = useRef(searchQuery);

  // Loading & Error
  const [error, setError] = useState<APIResponse<unknown> | null>(null);
  const [fullyLoaded, setFullyLoaded] = useState<boolean>(false);

  const [collectionItems, setCollectionItems] = useState<CollectionItem[]>([]);

  // The collections with saved images, by library and rating key
  const [savedKeys, setSavedKeys] = useState<Set<string>>(new Set());

  // The collections your movie libraries could have
  const [suggestionsOpen, setSuggestionsOpen] = useState(false);

  // State to track the CollectionsPageStore values
  const {
    filteredLibraries,
    setFilteredLibraries,
    savedFilter,
    setSavedFilter,
    currentPage,
    setCurrentPage,
    itemsPerPage,
    setItemsPerPage,
    sortOption,
    setSortOption,
    sortOrder,
    setSortOrder,
    filteredAndSortedCollectionItems,
    setFilteredAndSortedCollectionItems,
  } = useCollectionsPageStore();

  // -------------------------------
  // Derived values
  // -------------------------------
  const paginatedItems = filteredAndSortedCollectionItems.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  );
  const totalPages = Math.ceil(filteredAndSortedCollectionItems.length / itemsPerPage);
  const hasCollections = collectionItems.some((item) => item.child_count > 0);

  // Set sortOption to "title" if its not title, numberOfItems
  useEffect(() => {
    if (sortOption !== "title" && sortOption !== "numberOfItems") {
      setSortOption("title");
      setSortOrder("desc");
    }
  }, [sortOption, setSortOption, setSortOrder]);

  // Get the collections, keeping the old ones showing during a refresh
  const fetchCollections = useCallback(async (keepShowing: boolean) => {
    if (isMounted.current && !keepShowing) return;
    setError(null);
    if (!keepShowing) {
      setFullyLoaded(false);
      setCollectionItems([]);
    }
    try {
      const [response, saved] = await Promise.all([GetMovieCollections(), GetSavedCollections()]);
      if (saved.status !== "error") {
        setSavedKeys(
          new Set(
            (saved.data?.collections ?? [])
              .filter((c) => c.collection)
              .map((c) => `${c.library_title}|${c.collection?.rating_key}`)
          )
        );
      }
      if (response.status === "error") {
        setError(response);
        setFullyLoaded(true);
        return false;
      }

      const fetchedCollectionItems = response.data?.collections || [];

      log("INFO", "Collections Page", "Fetched Collection Items:", `Fetched ${fetchedCollectionItems.length} items`, {
        fetchedCollectionItems,
      });
      setCollectionItems(fetchedCollectionItems);
      setFullyLoaded(true);
      return true;
    } catch (error) {
      setError(ReturnErrorMessage<unknown>(error));
      return false;
    } finally {
      isMounted.current = false;
    }
  }, []);

  useEffect(() => {
    fetchCollections(false);
    isMounted.current = true;
  }, [fetchCollections]);

  const [refreshing, handleRefresh] = useRefreshing(() => fetchCollections(true), {
    title: "Loading collections",
    doneTitle: "Collections loaded",
    errorTitle: "Could not load collections",
    detail: "From the media server",
  });

  useEffect(() => {
    if (searchQuery !== prevSearchQuery.current) {
      setCurrentPage(1);
      prevSearchQuery.current = searchQuery;
    }
  }, [searchQuery, setCurrentPage]);

  // Filter Items
  useEffect(() => {
    const filterAndSortItems = async () => {
      let items = [...collectionItems];

      // Filter out items with no ChildCount
      items = items.filter((item) => item.child_count > 0);

      // Sort items by Title
      if (sortOption === "title") {
        if (sortOrder === "asc") {
          items.sort((a, b) => a.title.localeCompare(b.title));
        } else if (sortOrder === "desc") {
          items.sort((a, b) => b.title.localeCompare(a.title));
        }
      } else if (sortOption === "numberOfItems") {
        if (sortOrder === "asc") {
          items.sort((a, b) => a.child_count - b.child_count);
        } else if (sortOrder === "desc") {
          items.sort((a, b) => b.child_count - a.child_count);
        }
      }

      // Filter by Libraries
      if (filteredLibraries.length > 0) {
        items = items.filter((item) => item.library_title && filteredLibraries.includes(item.library_title));
      }

      // Filter by whether the collection images are saved
      if (savedFilter) {
        items = items.filter(
          (item) => savedKeys.has(`${item.library_title}|${item.rating_key}`) === (savedFilter === "saved")
        );
      }

      // Filter out items by search
      const filteredItems = searchItems(items, searchQuery, {
        getTitle: (item) => item.title,
        getLibraryTitle: (item) => item.library_title,
        getID: (item) => item.rating_key,
      });

      // Store the filtered and sorted items in local storage
      setFilteredAndSortedCollectionItems(filteredItems);
    };

    filterAndSortItems();
  }, [
    collectionItems,
    filteredLibraries,
    savedFilter,
    savedKeys,
    sortOption,
    sortOrder,
    setFilteredAndSortedCollectionItems,
    searchQuery,
  ]);

  if (error) {
    return <ErrorMessage error={error} />;
  }

  return (
    <div className="flex items-center justify-center">
      {fullyLoaded ? (
        <div className="pb-4 px-4 sm:px-10 w-full">
          {/* Filter & Sort Controls, and the collections to create */}
          <div className="w-full flex flex-wrap items-center justify-center gap-2 mb-4 mt-4">
            <FilterCollections
              librarySections={[...new Set(collectionItems.map((item) => item.library_title || "Unknown"))]}
              filteredLibraries={filteredLibraries}
              setFilteredLibraries={setFilteredLibraries}
              savedFilter={savedFilter}
              setSavedFilter={setSavedFilter}
              sortOption={sortOption}
              setSortOption={setSortOption}
              sortOrder={sortOrder}
              setSortOrder={setSortOrder}
              setCurrentPage={setCurrentPage}
              itemsPerPage={itemsPerPage}
              setItemsPerPage={setItemsPerPage}
            />
            <Button variant="outline" className="cursor-pointer gap-2" onClick={() => setSuggestionsOpen(true)}>
              <Sparkles className="h-4 w-4" />
              Collections to Create
            </Button>
          </div>
          <CollectionSuggestionsModal
            open={suggestionsOpen}
            onOpenChange={setSuggestionsOpen}
            onCreated={() => void fetchCollections(true)}
          />

          {/* No collections on the media server yet */}
          {!hasCollections && (
            <div className="mt-10 flex flex-col items-center gap-3 text-center">
              <p className="text-muted-foreground">Your media server has no collections yet.</p>
              <Button className="cursor-pointer gap-2" onClick={() => setSuggestionsOpen(true)}>
                <Sparkles className="h-4 w-4" />
                Find collections to create
              </Button>
            </div>
          )}

          {/* Grid of Cards */}
          <ResponsiveGrid size="regular" className={HOME_CARD_GRID_GAP}>
            {paginatedItems.length === 0 &&
            fullyLoaded &&
            (searchQuery || filteredLibraries.length > 0 || savedFilter) ? (
              <div className="col-span-full text-center text-red-500">
                <ErrorMessage
                  error={ReturnErrorMessage<string>(
                    `No${savedFilter === "saved" ? " saved" : savedFilter === "not_saved" ? " unsaved" : ""} collection items found${searchQuery ? ` matching "${searchQuery}"` : ""} in ${
                      filteredLibraries.length > 0 ? filteredLibraries.join(", ") : "any library"
                    }`
                  )}
                />
              </div>
            ) : (
              paginatedItems.map((item, index) => (
                <HomeMediaItemCard
                  key={`${item.library_title}-${item.rating_key}`}
                  item={item}
                  priority={index < 6}
                  saved={savedKeys.has(`${item.library_title}|${item.rating_key}`)}
                />
              ))
            )}
          </ResponsiveGrid>

          {/* Pagination */}
          {hasCollections && (
            <CustomPagination
              currentPage={currentPage}
              totalPages={totalPages}
              setCurrentPage={setCurrentPage}
              scrollToTop={true}
              filterItemsLength={filteredAndSortedCollectionItems.length}
              itemsPerPage={itemsPerPage}
            />
          )}

          {/* Refresh Button */}
          <RefreshButton onClick={() => void handleRefresh()} refreshing={refreshing} />
        </div>
      ) : (
        <Loader className="mt-20" message="Loading Collection Items" />
      )}
    </div>
  );
}
