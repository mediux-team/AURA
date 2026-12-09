import { UpdateAppConfigSection } from "@/services/config/update-section";
import { create } from "zustand";
import { persist } from "zustand/middleware";

import { useMemo } from "react";

import { DEFAULT_HOME_PAGE, type HomePage, isHomePage } from "@/lib/home-page";
import { log } from "@/lib/logger";
import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { GlobalStore } from "@/lib/stores/stores";

import type { AppConfigUserPreferences, PageView } from "@/types/config/config";
import {
  DOWNLOAD_DEFAULT_TYPE_OPTIONS,
  type TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS,
  type TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS,
} from "@/types/ui-options";

// The same as DefaultSimultaneousDownloads in aura
export const DEFAULT_SIMULTANEOUS_DOWNLOADS = 3;

// User Preferences are saved in the aura config, so they're the same on every device.
// They are also kept locally, so pages don't show the defaults while loading.

interface UserPreferences {
  downloadDefaults: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[];
  libraryDownloadDefaults: Record<string, TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[]>; // A library's own Download Defaults, by library title
  showOnlyDownloadDefaults: boolean;
  showDateModified: boolean;
  rotateSearchHints: boolean; // The search bar's placeholder cycles through what it searches
  defaultAutoAddNewCollectionItems: boolean;
  defaultAutoUpgrade: boolean;
  defaultCollectionAutoDownload: boolean;
  defaultAddToDBOnly: boolean;
  autoDownloadNewItems: boolean;
  autoUpgradeSets: boolean;
  favoriteCreators: string[]; // MediUX usernames ranked best first
  favoriteCreatorsByType: Partial<Record<TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS, string[]>>; // An image type's own favorite creators, ranked best first
  pageViews: Record<string, PageView>; // Each page's sort and filter options, by page
  simultaneousDownloads: number; // How many images each download gets at once, and how many queue jobs run at once
  homePage: HomePage; // The page aura opens on
}

// The pages whose sort and filter options are saved, the same as PageViewPages in aura
export type PageViewPage =
  | "home"
  | "home_sections"
  | "saved_sets"
  | "saved_collections"
  | "collections"
  | "logs"
  | "media_item"
  | "download_queue"
  | "statistics"
  | "search";

export type UserPreferencesSaveStatus = "idle" | "saving" | "saved" | "error";

interface UserPreferencesStore extends UserPreferences {
  // Whether the last change was saved to the server, shown in Settings
  saveStatus: UserPreferencesSaveStatus;
  saveError?: string;
  // Save the current preferences again after a failed save
  retrySave: () => void;
  setDownloadDefaults: (downloadDefaults: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[]) => void;
  // A library's own Download Defaults, or null to use the main ones
  setLibraryDownloadDefaults: (library: string, types: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[] | null) => void;
  setShowOnlyDownloadDefaults: (showOnlyDownloadDefaults: boolean) => void;
  setShowDateModified: (showDateModified: boolean) => void;
  setRotateSearchHints: (rotateSearchHints: boolean) => void;
  setDefaultAutoAddNewCollectionItems: (defaultAutoAddNewCollectionItems: boolean) => void;
  setDefaultAutoUpgrade: (defaultAutoUpgrade: boolean) => void;
  setDefaultCollectionAutoDownload: (defaultCollectionAutoDownload: boolean) => void;
  setDefaultAddToDBOnly: (defaultAddToDBOnly: boolean) => void;
  setAutoDownloadNewItems: (autoDownloadNewItems: boolean) => void;
  setAutoUpgradeSets: (autoUpgradeSets: boolean) => void;
  setFavoriteCreators: (favoriteCreators: string[]) => void;
  // An image type's own favorite creators, or null to use Your Favorite Creators
  setFavoriteCreatorsForType: (imageType: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS, favoriteCreators: string[] | null) => void;
  setPageView: (page: PageViewPage, view: PageView) => void;
  setSimultaneousDownloads: (simultaneousDownloads: number) => void;
  setHomePage: (homePage: HomePage) => void;
  // Apply the preferences from the aura config, without saving them again
  applyServerPreferences: (preferences: UserPreferences) => void;
  hasHydrated: boolean;
  hydrate: () => void;
  clear: () => void;
}

const defaultPreferences = (): UserPreferences => ({
  downloadDefaults: DOWNLOAD_DEFAULT_TYPE_OPTIONS.map((option) => option.value),
  libraryDownloadDefaults: {},
  showOnlyDownloadDefaults: false,
  showDateModified: false,
  rotateSearchHints: true,
  defaultAutoAddNewCollectionItems: false,
  defaultAutoUpgrade: true,
  defaultCollectionAutoDownload: true,
  defaultAddToDBOnly: false,
  autoDownloadNewItems: false,
  autoUpgradeSets: false,
  favoriteCreators: [],
  favoriteCreatorsByType: {},
  pageViews: {},
  simultaneousDownloads: DEFAULT_SIMULTANEOUS_DOWNLOADS,
  homePage: DEFAULT_HOME_PAGE,
});

const toServerPreferences = (preferences: UserPreferences): AppConfigUserPreferences => ({
  download_defaults: preferences.downloadDefaults,
  library_download_defaults: preferences.libraryDownloadDefaults,
  show_only_download_defaults: preferences.showOnlyDownloadDefaults,
  show_date_modified: preferences.showDateModified,
  rotate_search_hints: preferences.rotateSearchHints,
  default_auto_add_new_collection_items: preferences.defaultAutoAddNewCollectionItems,
  default_auto_upgrade: preferences.defaultAutoUpgrade,
  default_collection_auto_download: preferences.defaultCollectionAutoDownload,
  default_add_to_db_only: preferences.defaultAddToDBOnly,
  auto_download_new_items: preferences.autoDownloadNewItems,
  auto_upgrade_sets: preferences.autoUpgradeSets,
  favorite_creators: preferences.favoriteCreators,
  favorite_creators_by_type: preferences.favoriteCreatorsByType,
  page_views: preferences.pageViews,
  simultaneous_downloads: preferences.simultaneousDownloads,
  home_page: preferences.homePage,
});

const fromServerPreferences = (preferences: AppConfigUserPreferences): UserPreferences => ({
  downloadDefaults: preferences.download_defaults ?? [],
  libraryDownloadDefaults: preferences.library_download_defaults ?? {},
  showOnlyDownloadDefaults: preferences.show_only_download_defaults ?? false,
  showDateModified: preferences.show_date_modified ?? false,
  rotateSearchHints: preferences.rotate_search_hints ?? true,
  defaultAutoAddNewCollectionItems: preferences.default_auto_add_new_collection_items ?? false,
  defaultAutoUpgrade: preferences.default_auto_upgrade ?? true,
  defaultCollectionAutoDownload: preferences.default_collection_auto_download ?? true,
  defaultAddToDBOnly: preferences.default_add_to_db_only ?? false,
  autoDownloadNewItems: preferences.auto_download_new_items ?? false,
  autoUpgradeSets: preferences.auto_upgrade_sets ?? false,
  favoriteCreators: preferences.favorite_creators ?? [],
  favoriteCreatorsByType: preferences.favorite_creators_by_type ?? {},
  pageViews: preferences.page_views ?? {},
  simultaneousDownloads: preferences.simultaneous_downloads || DEFAULT_SIMULTANEOUS_DOWNLOADS,
  homePage: isHomePage(preferences.home_page) ? preferences.home_page : DEFAULT_HOME_PAGE,
});

const preferencesEqual = (a: UserPreferences, b: UserPreferences) =>
  JSON.stringify(toServerPreferences(a)) === JSON.stringify(toServerPreferences(b));

// Save shortly after the last change, so quick changes are saved together
const SAVE_DELAY_MS = 400;
const SAVED_MESSAGE_MS = 2500;
let saveTimer: ReturnType<typeof setTimeout> | null = null;
let savedMessageTimer: ReturnType<typeof setTimeout> | null = null;
let savesInProgress = 0;

const queueServerSave = () => {
  if (saveTimer) clearTimeout(saveTimer);
  if (savedMessageTimer) clearTimeout(savedMessageTimer);
  useUserPreferencesStore.setState({ saveStatus: "saving", saveError: undefined });
  saveTimer = setTimeout(async () => {
    saveTimer = null;
    savesInProgress++;
    const response = await UpdateAppConfigSection(
      "user_preferences",
      toServerPreferences(useUserPreferencesStore.getState()) as unknown as Record<string, unknown>
    );
    savesInProgress--;
    // A newer change is waiting to be saved
    if (saveTimer) return;
    if (response.status === "error") {
      log("ERROR", "User Preferences", "Save", `Failed to save user preferences: ${response.error?.message}`);
      useUserPreferencesStore.setState({
        saveStatus: "error",
        saveError: response.error?.message || "Failed to save",
      });
      return;
    }
    useUserPreferencesStore.setState({ saveStatus: "saved" });
    savedMessageTimer = setTimeout(() => {
      if (useUserPreferencesStore.getState().saveStatus === "saved") {
        useUserPreferencesStore.setState({ saveStatus: "idle" });
      }
    }, SAVED_MESSAGE_MS);
    // Keep the config status in sync
    if (response.data?.status) {
      useOnboardingStore.getState().setStatus(response.data.status);
    }
  }, SAVE_DELAY_MS);
};

export const useUserPreferencesStore = create<UserPreferencesStore>()(
  persist(
    (set) => ({
      ...defaultPreferences(),
      setDownloadDefaults: (downloadDefaults: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[]) => {
        set({ downloadDefaults });
        queueServerSave();
      },
      setLibraryDownloadDefaults: (library, types) => {
        set((state) => {
          const libraryDownloadDefaults = { ...state.libraryDownloadDefaults };
          if (types && types.length > 0) libraryDownloadDefaults[library] = types;
          else delete libraryDownloadDefaults[library];
          return { libraryDownloadDefaults };
        });
        queueServerSave();
      },
      setShowOnlyDownloadDefaults: (showOnlyDownloadDefaults: boolean) => {
        set({ showOnlyDownloadDefaults });
        queueServerSave();
      },
      setShowDateModified: (showDateModified: boolean) => {
        set({ showDateModified });
        queueServerSave();
      },
      setRotateSearchHints: (rotateSearchHints: boolean) => {
        set({ rotateSearchHints });
        queueServerSave();
      },
      setDefaultAutoAddNewCollectionItems: (defaultAutoAddNewCollectionItems: boolean) => {
        set({ defaultAutoAddNewCollectionItems });
        queueServerSave();
      },
      setDefaultAutoUpgrade: (defaultAutoUpgrade: boolean) => {
        set({ defaultAutoUpgrade });
        queueServerSave();
      },
      setDefaultCollectionAutoDownload: (defaultCollectionAutoDownload: boolean) => {
        set({ defaultCollectionAutoDownload });
        queueServerSave();
      },
      setDefaultAddToDBOnly: (defaultAddToDBOnly: boolean) => {
        set({ defaultAddToDBOnly });
        queueServerSave();
      },
      setAutoDownloadNewItems: (autoDownloadNewItems: boolean) => {
        set({ autoDownloadNewItems });
        queueServerSave();
      },
      setAutoUpgradeSets: (autoUpgradeSets: boolean) => {
        set({ autoUpgradeSets });
        queueServerSave();
      },
      setFavoriteCreators: (favoriteCreators: string[]) => {
        set({ favoriteCreators });
        queueServerSave();
      },
      setFavoriteCreatorsForType: (imageType, favoriteCreators) => {
        set((state) => {
          const favoriteCreatorsByType = { ...state.favoriteCreatorsByType };
          if (favoriteCreators && favoriteCreators.length > 0) favoriteCreatorsByType[imageType] = favoriteCreators;
          else delete favoriteCreatorsByType[imageType];
          return { favoriteCreatorsByType };
        });
        queueServerSave();
      },
      setPageView: (page, view) => {
        set((state) => ({ pageViews: { ...state.pageViews, [page]: view } }));
        queueServerSave();
      },
      setSimultaneousDownloads: (simultaneousDownloads: number) => {
        set({ simultaneousDownloads });
        queueServerSave();
      },
      setHomePage: (homePage: HomePage) => {
        set({ homePage });
        queueServerSave();
      },
      applyServerPreferences: (preferences: UserPreferences) => set(preferences),
      saveStatus: "idle",
      saveError: undefined,
      retrySave: () => queueServerSave(),
      hasHydrated: false,
      hydrate: () => set({ hasHydrated: true }),
      // Clears the local copy only. The saved preferences are applied on the next load
      clear: () => set(defaultPreferences()),
    }),
    {
      name: "UserPreferences",
      storage: GlobalStore,
      partialize: (state) => ({
        downloadDefaults: state.downloadDefaults,
        libraryDownloadDefaults: state.libraryDownloadDefaults,
        showOnlyDownloadDefaults: state.showOnlyDownloadDefaults,
        showDateModified: state.showDateModified,
        rotateSearchHints: state.rotateSearchHints,
        defaultAutoAddNewCollectionItems: state.defaultAutoAddNewCollectionItems,
        defaultAutoUpgrade: state.defaultAutoUpgrade,
        defaultCollectionAutoDownload: state.defaultCollectionAutoDownload,
        defaultAddToDBOnly: state.defaultAddToDBOnly,
        autoDownloadNewItems: state.autoDownloadNewItems,
        autoUpgradeSets: state.autoUpgradeSets,
        favoriteCreators: state.favoriteCreators,
        favoriteCreatorsByType: state.favoriteCreatorsByType,
        pageViews: state.pageViews,
        simultaneousDownloads: state.simultaneousDownloads,
        homePage: state.homePage,
      }),
      onRehydrateStorage: () => (state) => {
        state?.hydrate();
      },
    }
  )
);

// Preferences used to be saved on each device only.
// The first time a device syncs, upload its preferences if the config still has the defaults.
const SYNCED_KEY = "UserPreferencesSynced";

const syncFromServer = () => {
  if (typeof window === "undefined") return;
  const store = useUserPreferencesStore.getState();
  const serverPreferences = useOnboardingStore.getState().status?.current_setup?.user_preferences;
  if (!store.hasHydrated || !serverPreferences) return;

  // Don't replace a change that is still being saved
  if (saveTimer || savesInProgress > 0) return;

  const server = fromServerPreferences(serverPreferences);
  const local: UserPreferences = {
    downloadDefaults: store.downloadDefaults,
    libraryDownloadDefaults: store.libraryDownloadDefaults ?? {},
    showOnlyDownloadDefaults: store.showOnlyDownloadDefaults,
    showDateModified: store.showDateModified,
    rotateSearchHints: store.rotateSearchHints ?? true,
    defaultAutoAddNewCollectionItems: store.defaultAutoAddNewCollectionItems,
    defaultAutoUpgrade: store.defaultAutoUpgrade ?? true,
    defaultCollectionAutoDownload: store.defaultCollectionAutoDownload ?? true,
    defaultAddToDBOnly: store.defaultAddToDBOnly,
    autoDownloadNewItems: store.autoDownloadNewItems ?? false,
    autoUpgradeSets: store.autoUpgradeSets ?? false,
    favoriteCreators: store.favoriteCreators ?? [],
    favoriteCreatorsByType: store.favoriteCreatorsByType ?? {},
    pageViews: store.pageViews ?? {},
    simultaneousDownloads: store.simultaneousDownloads || DEFAULT_SIMULTANEOUS_DOWNLOADS,
    homePage: isHomePage(store.homePage) ? store.homePage : DEFAULT_HOME_PAGE,
  };

  let synced: boolean;
  try {
    synced = localStorage.getItem(SYNCED_KEY) === "true";
    localStorage.setItem(SYNCED_KEY, "true");
  } catch {
    // Without localStorage, use the config's preferences
    synced = true;
  }

  if (!synced && preferencesEqual(server, defaultPreferences()) && !preferencesEqual(local, defaultPreferences())) {
    log("INFO", "User Preferences", "Sync", "Uploading this device's preferences to the aura config");
    queueServerSave();
    return;
  }

  if (!preferencesEqual(server, local)) {
    store.applyServerPreferences(server);
  }
};

// Sync when the config status changes, and once the local preferences have loaded
useOnboardingStore.subscribe((state, previous) => {
  if (state.status?.current_setup?.user_preferences !== previous.status?.current_setup?.user_preferences) {
    syncFromServer();
  }
});
useUserPreferencesStore.subscribe((state, previous) => {
  if (state.hasHydrated && !previous.hasHydrated) {
    syncFromServer();
  }
});
syncFromServer();

// The Download Defaults for an item in the library. A library with its own uses them, with the collection types from the main ones.
export const downloadDefaultsFor = (
  state: Pick<UserPreferences, "downloadDefaults" | "libraryDownloadDefaults">,
  libraryTitle?: string
): TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[] => {
  const libraryDefaults = libraryTitle ? state.libraryDownloadDefaults?.[libraryTitle] : undefined;
  if (!libraryDefaults || libraryDefaults.length === 0) return state.downloadDefaults;
  return [...libraryDefaults, ...state.downloadDefaults.filter((type) => type.startsWith("collection_"))];
};

// useDownloadDefaults is the Download Defaults for an item in the library, and a setter that changes the library's own when it has them
export const useDownloadDefaults = (libraryTitle?: string) => {
  const downloadDefaults = useUserPreferencesStore((state) => state.downloadDefaults);
  const libraryDownloadDefaults = useUserPreferencesStore((state) => state.libraryDownloadDefaults);
  const setDownloadDefaults = useUserPreferencesStore((state) => state.setDownloadDefaults);
  const setLibraryDownloadDefaults = useUserPreferencesStore((state) => state.setLibraryDownloadDefaults);

  const libraryDefaults = libraryTitle ? libraryDownloadDefaults?.[libraryTitle] : undefined;
  const hasOwn = !!libraryDefaults && libraryDefaults.length > 0;
  // The same list until the preferences change, as pages use it in effects
  const types = useMemo(
    () => downloadDefaultsFor({ downloadDefaults, libraryDownloadDefaults }, libraryTitle),
    [downloadDefaults, libraryDownloadDefaults, libraryTitle]
  );

  const setTypes = (next: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[]) => {
    if (!hasOwn || !libraryTitle) {
      setDownloadDefaults(next);
      return;
    }
    // The library keeps its item types, at least one, and the collection types are the main ones
    const itemTypes = next.filter((type): type is TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS => !type.startsWith("collection_"));
    if (itemTypes.length > 0) setLibraryDownloadDefaults(libraryTitle, itemTypes);
    const collectionTypes = next.filter((type) => type.startsWith("collection_"));
    const mainItemTypes = downloadDefaults.filter((type) => !type.startsWith("collection_"));
    const mainCollectionTypes = downloadDefaults.filter((type) => type.startsWith("collection_"));
    if (JSON.stringify(collectionTypes) !== JSON.stringify(mainCollectionTypes)) {
      setDownloadDefaults([...mainItemTypes, ...collectionTypes]);
    }
  };

  return { types, setTypes, hasOwn };
};
