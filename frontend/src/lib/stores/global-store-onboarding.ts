import { setServerTimeZone } from "@/helper/format-date-last-updates";
import type { AppConfigStatus_Response } from "@/services/config/status";
import { GetAppConfigStatus } from "@/services/config/status";
import { create } from "zustand";
import { persist } from "zustand/middleware";

import { GlobalStore } from "@/lib/stores/stores";

import type { APIResponse } from "@/types/api/api-response";
import type { AppStatusResponse } from "@/types/config/response-status";

interface OnboardingStore {
  status: AppStatusResponse | null;
  loading: boolean;
  error: string | null;

  setStatus: (status: AppStatusResponse | null) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;

  fetchStatus: () => Promise<void>;
  clear: () => void;

  hasHydrated: boolean;
  hydrate: () => void;
}

export const useOnboardingStore = create<OnboardingStore>()(
  persist(
    (set) => ({
      status: null,
      loading: false,
      error: null,

      setStatus: (status) => set({ status }),
      setLoading: (loading) => set({ loading }),
      setError: (error) => set({ error }),

      fetchStatus: async () => {
        set({ loading: true, error: null });
        try {
          const response: APIResponse<AppConfigStatus_Response> = await GetAppConfigStatus();
          set({ status: response.data?.status, loading: false });
        } catch (err: unknown) {
          const message = err instanceof Error ? err.message : "Failed to fetch onboarding status";
          // Clear status on failure
          set({ status: null, error: message, loading: false });
        }
      },

      clear: () => set({ status: null, loading: false, error: null }),

      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),
    }),
    {
      name: "Onboarding",
      storage: GlobalStore,
      partialize: () => ({}),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// Dates are shown in the server's time zone
useOnboardingStore.subscribe((state) => setServerTimeZone(state.status?.server_time_zone));

// useHasCollections is whether the media server has any collections. It's true until the status says otherwise.
export const useHasCollections = () => useOnboardingStore((state) => state.status?.has_collections !== false);
