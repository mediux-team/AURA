import { create } from "zustand";
import { persist } from "zustand/middleware";

import { GlobalStore } from "@/lib/stores/stores";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

interface MediaStore {
  mediaItem: MediaItem | null;
  setMediaItem: (mediaItem: MediaItem | null) => void;

  clear: () => void;

  hasHydrated: boolean;
  hydrate: () => void;
}

export const useMediaStore = create<MediaStore>()(
  persist(
    (set) => ({
      mediaItem: null,
      setMediaItem: (mediaItem) => set({ mediaItem }),

      clear: () => set({ mediaItem: null }),

      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),
    }),
    {
      name: "CurrentMedia",
      storage: GlobalStore,
      // Version 1 renamed user_created to creator, so an item saved before it is dropped
      version: 1,
      migrate: () => ({ mediaItem: null }),
      partialize: (state) => ({
        mediaItem: state.mediaItem,
      }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);
