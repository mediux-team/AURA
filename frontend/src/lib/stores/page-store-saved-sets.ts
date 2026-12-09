import { create } from "zustand";
import { persist } from "zustand/middleware";

import { syncPageView } from "@/lib/stores/page-view-sync";
import { PageStore } from "@/lib/stores/stores";

import type { PaginationStore, SortStore } from "@/types/store-interfaces";
import type {
  TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS,
  TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
  TYPE_SAVED_SET_VIEW_TYPE_OPTIONS,
  TYPE_SORT_ORDER_OPTIONS,
} from "@/types/ui-options";

interface SavedSets_PageStore extends SortStore<string, TYPE_SORT_ORDER_OPTIONS>, PaginationStore<number, number> {
  // The Saved Sets or Saved Collections tab
  tab: "sets" | "collections";
  setTab: (tab: "sets" | "collections") => void;

  // View Store
  viewOption: TYPE_SAVED_SET_VIEW_TYPE_OPTIONS;
  setViewOption: (option: TYPE_SAVED_SET_VIEW_TYPE_OPTIONS) => void;

  // Library Filter
  filteredLibraries: string[];
  setFilteredLibraries: (libraries: string[]) => void;

  // AutoDownload Filter
  filterAutoDownload: TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS;
  setFilterAutoDownload: (val: TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS) => void;

  // Creator Filter
  filteredCreators: string[];
  setFilteredCreators: (creators: string[]) => void;

  // Selected Type Filter
  filteredTypes: string[];
  setFilteredTypes: (types: string[]) => void;

  // MultiSet Filter
  filterMultiSetOnly: boolean;
  setFilterMultiSetOnly: (value: boolean) => void;

  // Media Item on Server Filter
  filterMediaItemOnServer: TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS;
  setFilterMediaItemOnServer: (value: TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS) => void;

  // Hydration and Clear
  hasHydrated: boolean;
  hydrate: () => void;
  clear: () => void;
}

export const useSavedSetsPageStore = create<SavedSets_PageStore>()(
  persist(
    (set) => ({
      tab: "sets",
      setTab: (tab) => set({ tab }),

      sortOption: "date_downloaded",
      setSortOption: (option) => set({ sortOption: option }),

      sortOrder: "desc",
      setSortOrder: (order) => set({ sortOrder: order }),

      currentPage: 1,
      setCurrentPage: (page) => set({ currentPage: page }),

      itemsPerPage: 20,
      setItemsPerPage: (itemsPerPage) => set({ itemsPerPage }),

      viewOption: "card",
      setViewOption: (option) => set({ viewOption: option }),

      filteredLibraries: [],
      setFilteredLibraries: (libraries) => set({ filteredLibraries: libraries }),

      filterAutoDownload: "",
      setFilterAutoDownload: (value) => set({ filterAutoDownload: value }),

      filteredCreators: [],
      setFilteredCreators: (creators) => set({ filteredCreators: creators }),

      filteredTypes: [],
      setFilteredTypes: (types) => set({ filteredTypes: types }),

      filterMultiSetOnly: false,
      setFilterMultiSetOnly: (value) => set({ filterMultiSetOnly: value }),

      filterMediaItemOnServer: "",
      setFilterMediaItemOnServer: (value) => set({ filterMediaItemOnServer: value }),

      // Hydration and Clear
      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),

      clear: () =>
        set({
          tab: "sets",
          sortOption: "date_downloaded",
          sortOrder: "desc",
          currentPage: 1,
          itemsPerPage: 20,
          viewOption: "card",
          filteredLibraries: [],
          filterAutoDownload: "",
          filteredCreators: [],
          filteredTypes: [],
          filterMultiSetOnly: false,
          filterMediaItemOnServer: "",
          hasHydrated: false,
        }),
    }),
    {
      name: "SavedSets",
      storage: PageStore,
      partialize: (state) => ({
        tab: state.tab,
        sortOption: state.sortOption,
        sortOrder: state.sortOrder,
        currentPage: state.currentPage,
        itemsPerPage: state.itemsPerPage,
        viewOption: state.viewOption,
        filteredLibraries: state.filteredLibraries,
        filterAutoDownload: state.filterAutoDownload,
        filteredCreators: state.filteredCreators,
        filteredTypes: state.filteredTypes,
        filterMultiSetOnly: state.filterMultiSetOnly,
        filterMediaItemOnServer: state.filterMediaItemOnServer,
      }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// The tab, sort and filter options are the same on every device
syncPageView("saved_sets", useSavedSetsPageStore, [
  "tab",
  "sortOption",
  "sortOrder",
  "itemsPerPage",
  "viewOption",
  "filteredLibraries",
  "filterAutoDownload",
  "filteredCreators",
  "filteredTypes",
  "filterMultiSetOnly",
  "filterMediaItemOnServer",
]);
