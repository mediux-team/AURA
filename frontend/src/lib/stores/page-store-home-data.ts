import { create } from "zustand";
import { persist } from "zustand/middleware";

import { PageStore } from "@/lib/stores/stores";

import type { Home, HomeNewSets } from "@/types/home";

// The last Home page and New Sets loaded, shown right away while they load again
interface HomeData_PageStore {
  home: Home | null;
  setHome: (home: Home) => void;
  newSets: HomeNewSets | null;
  setNewSets: (newSets: HomeNewSets | null) => void;

  // Hydration and Clear
  hasHydrated: boolean;
  hydrate: () => void;
  clear: () => void;
}

export const useHomeDataStore = create<HomeData_PageStore>()(
  persist(
    (set) => ({
      home: null,
      setHome: (home) => set({ home }),
      newSets: null,
      setNewSets: (newSets) => set({ newSets }),

      // Hydration and Clear
      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),

      clear: () => set({ home: null, newSets: null }),
    }),
    {
      name: "HomeData",
      storage: PageStore,
      partialize: (state) => ({ home: state.home, newSets: state.newSets }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);
