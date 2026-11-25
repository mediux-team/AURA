import { GetAllDownloadQueueItems } from "@/services/downloads/queue-get";
import { create } from "zustand";

// The number of Download Queue jobs waiting to download, shown in the navbar
interface QueueWaitingStore {
  waitingCount: number;
  refreshWaitingCount: () => Promise<void>;
}

export const useQueueWaitingStore = create<QueueWaitingStore>()((set) => ({
  waitingCount: 0,
  refreshWaitingCount: async () => {
    // Only the totals are needed
    const response = await GetAllDownloadQueueItems(1, 0);
    if (response.status === "success" && response.data) {
      set({ waitingCount: Math.max(response.data.all_total - (response.data.processing?.length ?? 0), 0) });
    }
  },
}));
