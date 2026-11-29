import { create } from "zustand";
import { persist } from "zustand/middleware";

import { syncPageView } from "@/lib/stores/page-view-sync";
import { PageStore } from "@/lib/stores/stores";

import type { PaginationStore, SortStore } from "@/types/store-interfaces";
import type {
  TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS,
  TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
  TYPE_SORT_ORDER_OPTIONS,
} from "@/types/ui-options";

interface SavedCollections_PageStore
  extends SortStore<string, TYPE_SORT_ORDER_OPTIONS>, PaginationStore<number, number> {
  filteredLibraries: string[];
  setFilteredLibraries: (libraries: string[]) => void;

  // collection_poster and collection_backdrop
  filteredTypes: string[];
  setFilteredTypes: (types: string[]) => void;

  filterAutoDownload: TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS;
  setFilterAutoDownload: (value: TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS) => void;

  filterOnServer: TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS;
  setFilterOnServer: (value: TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS) => void;

  filteredCreators: string[];
  setFilteredCreators: (creators: string[]) => void;

  hasHydrated: boolean;
  hydrate: () => void;
  clear: () => void;
}

const defaults = {
  sortOption: "date_downloaded",
  sortOrder: "desc" as TYPE_SORT_ORDER_OPTIONS,
  currentPage: 1,
  itemsPerPage: 20,
  filteredLibraries: [],
  filteredTypes: [],
  filterAutoDownload: "" as TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS,
  filterOnServer: "" as TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
  filteredCreators: [],
};

export const useSavedCollectionsPageStore = create<SavedCollections_PageStore>()(
  persist(
    (set) => ({
      ...defaults,
      setSortOption: (option) => set({ sortOption: option }),
      setSortOrder: (order) => set({ sortOrder: order }),
      setCurrentPage: (page) => set({ currentPage: page }),
      setItemsPerPage: (itemsPerPage) => set({ itemsPerPage }),
      setFilteredLibraries: (libraries) => set({ filteredLibraries: libraries }),
      setFilteredTypes: (types) => set({ filteredTypes: types }),
      setFilterAutoDownload: (value) => set({ filterAutoDownload: value }),
      setFilterOnServer: (value) => set({ filterOnServer: value }),
      setFilteredCreators: (creators) => set({ filteredCreators: creators }),

      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),
      clear: () => set({ ...defaults, hasHydrated: false }),
    }),
    {
      name: "SavedCollections",
      storage: PageStore,
      partialize: (state) => ({
        sortOption: state.sortOption,
        sortOrder: state.sortOrder,
        currentPage: state.currentPage,
        itemsPerPage: state.itemsPerPage,
        filteredLibraries: state.filteredLibraries,
        filteredTypes: state.filteredTypes,
        filterAutoDownload: state.filterAutoDownload,
        filterOnServer: state.filterOnServer,
        filteredCreators: state.filteredCreators,
      }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// The sort and filter options are the same on every device
syncPageView("saved_collections", useSavedCollectionsPageStore, [
  "sortOption",
  "sortOrder",
  "itemsPerPage",
  "filteredLibraries",
  "filteredTypes",
  "filterAutoDownload",
  "filterOnServer",
  "filteredCreators",
]);
