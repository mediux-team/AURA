import { create } from "zustand";
import { persist } from "zustand/middleware";

import { syncPageView } from "@/lib/stores/page-view-sync";
import { PageStore } from "@/lib/stores/stores";

import type { HomeNewSetsScope } from "@/types/home";

// The sections of the Home page that can be hidden
export type HomeSection = "stats" | "new_sets" | "recently_added" | "activity";

interface HomeSections_PageStore {
  hiddenSections: HomeSection[];
  setSectionHidden: (section: HomeSection, hidden: boolean) => void;
  // Whether New Sets shows sets for your items or every set
  newSetsScope: HomeNewSetsScope;
  setNewSetsScope: (scope: HomeNewSetsScope) => void;
  // Whether New Sets shows favorite creators' sets first, else newest first
  newSetsFavoritesFirst: boolean;
  setNewSetsFavoritesFirst: (favoritesFirst: boolean) => void;

  // Hydration and Clear
  hasHydrated: boolean;
  hydrate: () => void;
  clear: () => void;
}

export const useHomeSectionsStore = create<HomeSections_PageStore>()(
  persist(
    (set) => ({
      hiddenSections: [],
      setSectionHidden: (section, hidden) =>
        set((state) => ({
          hiddenSections: hidden
            ? [...state.hiddenSections.filter((s) => s !== section), section]
            : state.hiddenSections.filter((s) => s !== section),
        })),
      newSetsScope: "all",
      setNewSetsScope: (newSetsScope) => set({ newSetsScope }),
      newSetsFavoritesFirst: false,
      setNewSetsFavoritesFirst: (newSetsFavoritesFirst) => set({ newSetsFavoritesFirst }),

      // Hydration and Clear
      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),

      clear: () => set({ hiddenSections: [], newSetsScope: "all", newSetsFavoritesFirst: false, hasHydrated: false }),
    }),
    {
      name: "HomeSections",
      storage: PageStore,
      partialize: (state) => ({
        hiddenSections: state.hiddenSections,
        newSetsScope: state.newSetsScope,
        newSetsFavoritesFirst: state.newSetsFavoritesFirst,
      }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// The same sections are hidden, and New Sets shows the same sets, on every device
syncPageView("home_sections", useHomeSectionsStore, ["hiddenSections", "newSetsScope", "newSetsFavoritesFirst"]);
