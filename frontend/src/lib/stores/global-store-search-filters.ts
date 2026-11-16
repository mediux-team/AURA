import { create } from "zustand";
import { persist } from "zustand/middleware";

import { syncPageView } from "@/lib/stores/page-view-sync";
import { GlobalStore } from "@/lib/stores/stores";

// The result types the search bar shows
export interface SearchFilters {
  mediaItem: boolean;
  collectionItem: boolean;
  mediuxCreator: boolean;
  savedSets: boolean;
}

const DEFAULT_SEARCH_FILTERS: SearchFilters = {
  mediaItem: true,
  collectionItem: true,
  mediuxCreator: true,
  savedSets: false,
};

interface SearchFiltersStore extends SearchFilters {
  toggleFilter: (filter: keyof SearchFilters) => void;

  hasHydrated: boolean;
  hydrate: () => void;
  clear: () => void;
}

export const useSearchFiltersStore = create<SearchFiltersStore>()(
  persist(
    (set) => ({
      ...DEFAULT_SEARCH_FILTERS,
      toggleFilter: (filter) => set((state) => ({ [filter]: !state[filter] })),

      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),
      clear: () => set(DEFAULT_SEARCH_FILTERS),
    }),
    {
      name: "SearchFilters",
      storage: GlobalStore,
      partialize: (state) => ({
        mediaItem: state.mediaItem,
        collectionItem: state.collectionItem,
        mediuxCreator: state.mediuxCreator,
        savedSets: state.savedSets,
      }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// The result types are the same on every device
syncPageView("search", useSearchFiltersStore, ["mediaItem", "collectionItem", "mediuxCreator", "savedSets"]);
