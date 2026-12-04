import { create } from "zustand";
import { persist } from "zustand/middleware";

import { syncPageView } from "@/lib/stores/page-view-sync";
import { PageStore } from "@/lib/stores/stores";

// The sections of the Home page that can be hidden
export type HomeSection = "stats" | "new_sets" | "recently_added" | "activity";

interface HomeSections_PageStore {
  hiddenSections: HomeSection[];
  setSectionHidden: (section: HomeSection, hidden: boolean) => void;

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

      // Hydration and Clear
      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),

      clear: () => set({ hiddenSections: [], hasHydrated: false }),
    }),
    {
      name: "HomeSections",
      storage: PageStore,
      partialize: (state) => ({ hiddenSections: state.hiddenSections }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// The same sections are hidden on every device
syncPageView("home_sections", useHomeSectionsStore, ["hiddenSections"]);
