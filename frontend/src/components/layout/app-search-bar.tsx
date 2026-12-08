"use client";

import type { CollectionItem } from "@/app/collections/page";
import { type SettingsSearchEntry, searchSettings, settingURL } from "@/helper/config/settings-search";
import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { makePlural } from "@/helper/make_plural";
import { ReturnErrorMessage } from "@/services/api-error-return";
import { HandleSearch } from "@/services/search/api-search";
import {
  Bookmark,
  Check,
  ChevronRight,
  Clapperboard,
  EyeOff,
  Film,
  Heart,
  Layers,
  ListFilter,
  type LucideIcon,
  Search,
  Settings,
  Star,
  Tv,
  User,
  UserIcon,
  X,
} from "lucide-react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";

import * as React from "react";
import { useEffect, useMemo, useRef, useState } from "react";

import Image from "next/image";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { ErrorMessage } from "@/components/shared/error-message";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import AuraSpinner from "@/components/ui/mediux-spinner";

import { cn } from "@/lib/cn";
import { log } from "@/lib/logger";
import { useCollectionStore } from "@/lib/stores/global-store-collection-store";
import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { useHasCollections } from "@/lib/stores/global-store-onboarding";
import { useSearchFiltersStore } from "@/lib/stores/global-store-search-filters";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import { extractInfoFromSearchQuery } from "@/hooks/search-query";

import type { APIResponse } from "@/types/api/api-response";
import type { DBSavedItem } from "@/types/database/db-poster-set";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";
import type { MediuxCreatorInfo } from "@/types/mediux/mediux-creator-follow-hide";

// Props for DynamicSearch component
// How long typing has to stop before searching
const SEARCH_DELAY_MS = 200;

export interface DynamicSearchProps {
  placeholder?: string;
  className?: string;
}

// An empty search bar cycles through what it finds, on bigger screens and on Home
const PLACEHOLDER_HINTS = ["Media Items", "Collections", "Saved Sets", "Creators"];
const PLACEHOLDER_HINT_MS = 1500;
const PLACEHOLDER_HINTS_QUERY = "(min-width: 768px)";

// Types for filter keys
type SearchTypeFilter = "mediaItem" | "collectionItem" | "mediuxCreator" | "savedSets";
const filterOrder: SearchTypeFilter[] = ["mediaItem", "collectionItem", "mediuxCreator", "savedSets"];

export function DynamicSearch({ placeholder = "Search", className }: DynamicSearchProps) {
  const router = useRouter();
  const pathname = usePathname();

  // --- States and Refs ---

  const [error, setError] = useState<APIResponse<unknown> | null>(null);

  // Global Search Store
  const { searchQuery, setSearchQuery } = useSearchQueryStore(); // Global store for search query

  const [searchInput, setSearchInput] = useState(searchQuery); // Local state for input field

  // Results UI States
  const [isExpanded, setIsExpanded] = useState(false);
  const [isSearching, setIsSearching] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  // Refs for click outside detection
  const inputRef = useRef<HTMLInputElement>(null);
  const resultsRef = useRef<HTMLDivElement>(null);

  // Media Store
  const { setMediaItem } = useMediaStore();
  const { setCollectionItem } = useCollectionStore();

  // The result types shown, saved so they're the same on every device
  const filters = useSearchFiltersStore();
  const favoriteCreators = useUserPreferencesStore((state) => state.favoriteCreators);

  // Focused Index for keyboard navigation
  const [focusedIndex, setFocusedIndex] = useState<number>(-1);
  const movedWithKeys = useRef(false);

  // The sections showing all their results, instead of the first few
  const [expandedSections, setExpandedSections] = useState<Set<string>>(new Set());

  // Where the results go on phones, under the navbar
  const [panelTop, setPanelTop] = useState(72);

  // The shortcut that focuses the search bar, for this computer
  const [shortcutLabel, setShortcutLabel] = useState("");

  // The placeholder hint shown while the search bar is empty, -1 for the plain placeholder on phones
  // A count of the changes, so each hint is a new element to animate even when the words come round again
  const [hintTick, setHintTick] = useState(-1);
  // Without collections, they're not searched or hinted
  const hasCollections = useHasCollections();
  const hints = hasCollections ? PLACEHOLDER_HINTS : PLACEHOLDER_HINTS.filter((hint) => hint !== "Collections");
  const hintIndex = hintTick < 0 ? -1 : hintTick % hints.length;
  // Phones only cycle on the Dashboard and Media Items, where there's room for it
  const isHome = pathname.startsWith("/dashboard") || pathname.startsWith("/media-items");
  const reduceMotion = useReducedMotion();
  // Off in User Preferences shows the plain placeholder
  const rotateSearchHints = useUserPreferencesStore((state) => state.rotateSearchHints);
  const showHint = rotateSearchHints && !searchInput && hintIndex >= 0;
  useEffect(() => {
    if (searchInput || !rotateSearchHints) return;
    // Each tick checks the screen size, so turning a tablet or resizing the window switches it
    const bigScreen = window.matchMedia(PLACEHOLDER_HINTS_QUERY);
    const cycles = () => isHome || bigScreen.matches;
    setHintTick(cycles() ? 0 : -1);
    const timer = setInterval(() => setHintTick((tick) => (cycles() ? tick + 1 : -1)), PLACEHOLDER_HINT_MS);
    return () => clearInterval(timer);
  }, [searchInput, isHome, rotateSearchHints]);

  // Search Results States
  const [searchResultMediaItems, setSearchResultMediaitems] = useState<MediaItem[]>([]);
  const [searchResultMediaItemLastUpdate, setSearchResultMediaItemLastUpdate] = useState<number>(0);
  const [searchResultCollections, setSearchResultCollections] = useState<CollectionItem[]>([]);
  const [searchResultCreators, setSearchResultCreators] = useState<MediuxCreatorInfo[]>([]);
  const [searchResultSavedSets, setSearchResultsSavedSets] = useState<DBSavedItem[]>([]);

  // --- Handlers and Effects ---

  // Input Change Handler
  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const value = e.target.value;
    setSearchInput(value);
    setIsExpanded(value.length > 0 || document.activeElement === inputRef.current);
    setFocusedIndex(-1);
    setExpandedSections(new Set());
  };

  // Input Focus Handler
  const handleInputFocus = () => {
    setIsExpanded(searchInput.length > 0);
  };

  // Toggle Filter Handler
  const toggleFilter = filters.toggleFilter;

  // Memoized Filtered Results
  const filteredMediaItems = useMemo(() => {
    return filters.mediaItem ? searchResultMediaItems : [];
  }, [searchResultMediaItems, filters.mediaItem]);

  const filteredCollections = useMemo(() => {
    return filters.collectionItem && hasCollections ? searchResultCollections : [];
  }, [searchResultCollections, filters.collectionItem, hasCollections]);

  const filteredCreators = useMemo(() => {
    return filters.mediuxCreator ? searchResultCreators : [];
  }, [searchResultCreators, filters.mediuxCreator]);

  const filteredSavedSets = useMemo(() => {
    return filters.savedSets ? searchResultSavedSets : [];
  }, [searchResultSavedSets, filters.savedSets]);

  // Show matching settings first. They are searched locally, so they show right away
  const settingsResults = useMemo(() => searchSettings(searchInput), [searchInput]);

  // Cmd/Ctrl+K or / focuses the search bar
  useEffect(() => {
    setShortcutLabel(/Mac|iPhone|iPad/.test(navigator.userAgent) ? "⌘K" : "Ctrl K");
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      const typing = target?.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target?.tagName ?? "");
      if ((e.key === "k" && (e.metaKey || e.ctrlKey)) || (e.key === "/" && !typing)) {
        e.preventDefault();
        inputRef.current?.focus();
        inputRef.current?.select();
      }
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, []);

  // On phones the results go across the screen, just under the navbar
  useEffect(() => {
    if (!isExpanded) return;
    const bottom = inputRef.current?.closest("nav")?.getBoundingClientRect().bottom;
    if (bottom) setPanelTop(Math.round(bottom) + 4);
  }, [isExpanded]);

  // Use Effect - To handle clicks outside the search results to close the dropdown
  useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (
        resultsRef.current &&
        !resultsRef.current.contains(event.target as Node) &&
        inputRef.current &&
        !inputRef.current.contains(event.target as Node)
      ) {
        setIsExpanded(false);
        setFocusedIndex(-1);
      }
    }
    document.addEventListener("mousedown", handleClickOutside);
    return () => {
      document.removeEventListener("mousedown", handleClickOutside);
    };
  }, [resultsRef, inputRef]);

  // Clear Results
  const clearAllResults = () => {
    setSearchResultMediaitems([]);
    setSearchResultMediaItemLastUpdate(0);
    setSearchResultCollections([]);
    setSearchResultCreators([]);
    setSearchResultsSavedSets([]);
  };

  // A search on the Settings page is for a setting, so clear it when leaving the page.
  // Opening a saved set from the results keeps it, as the Saved Sets page uses it
  const previousPath = useRef(pathname);
  const keepSearch = useRef(false);
  useEffect(() => {
    const leftSettings = previousPath.current.startsWith("/settings") && !pathname.startsWith("/settings");
    previousPath.current = pathname;
    if (!leftSettings) return;
    if (keepSearch.current) {
      keepSearch.current = false;
      return;
    }
    setSearchInput("");
    setSearchQuery("");
    setIsExpanded(false);
  }, [pathname, setSearchQuery]);

  // If the search query is changed externally, update the local input state
  useEffect(() => {
    if (searchQuery.trim() === "") {
      setSearchInput("");
      setIsSearching(false);
      clearAllResults();
    } else {
      setSearchInput(searchQuery);
    }
  }, [searchQuery]);

  // Use Effect - To perform search when searchInput changes, once typing stops for SEARCH_DELAY_MS
  useEffect(() => {
    if (searchInput.trim() === "") {
      setIsSearching(false);
      clearAllResults();
      setSearchQuery("");
      return;
    }

    setIsLoading(true);
    setIsSearching(true);
    // Typing or focusing the search bar opens the results, not the search. So a search kept from before doesn't open
    // them when a page loads, and changing the result types on a phone, which takes focus from the search bar, keeps them open.

    const delayDebounceFn = setTimeout(async () => {
      setIsSearching(true);
      setError(null);
      setSearchQuery(searchInput);

      try {
        const searchResp = await HandleSearch({
          searchQuery: searchInput,
          searchMediaItems: filters.mediaItem,
          searchCollectionItems: filters.collectionItem && hasCollections,
          searchMediuxCreators: filters.mediuxCreator,
          searchSavedSets: filters.savedSets,
        });
        if (searchResp.status === "error") {
          setError(searchResp);
          return;
        }
        const results = searchResp.data;
        const respError = searchResp.error;

        if (respError) {
          setError(searchResp);
        }

        setSearchResultMediaitems(results?.media_items || []);
        setSearchResultMediaItemLastUpdate(results?.media_items_last_full_update || 0);
        setSearchResultCollections(results?.collection_items || []);
        setSearchResultCreators(results?.mediux_creators || []);
        setSearchResultsSavedSets(results?.saved_sets || []);
      } catch (error) {
        clearAllResults();
        log("ERROR", "Search Bar", "Fetch", "Search failed");
        setError(ReturnErrorMessage<unknown>(error));
      } finally {
        setIsLoading(false);
      }
    }, SEARCH_DELAY_MS);

    return () => clearTimeout(delayDebounceFn);
  }, [
    filters.mediaItem,
    filters.collectionItem,
    filters.mediuxCreator,
    filters.savedSets,
    hasCollections,
    searchInput,
    setSearchQuery,
  ]);

  // Handle Setting Click
  const handleSettingClick = (entry: SettingsSearchEntry) => {
    setIsExpanded(false);
    router.push(settingURL(entry));
  };

  // Handle Media Item Click
  const handleMediaItemClick = (item: MediaItem) => {
    setMediaItem(item);
    setIsExpanded(false);
    router.push("/media-item/");
  };

  // Handle Collection Click
  const handleCollectionClick = (collection: CollectionItem) => {
    setCollectionItem(collection);
    setIsExpanded(false);
    router.push("/collection-item/");
  };

  // Handle MediUX Creator Click
  const handleCreatorClick = (username: string) => {
    setIsExpanded(false);
    setSearchQuery("");
    setSearchInput("");
    router.push(`/creator/${username}`);
  };

  // Handle Saved Sets Click
  const handleSavedSetsClick = (set: DBSavedItem) => {
    keepSearch.current = pathname.startsWith("/settings");
    setSearchQuery(
      `${set.media_item.title} Y:${set.media_item.year}: ID:${set.media_item.tmdb_id}: L:${set.media_item.library_title}:`
    );
    setIsExpanded(false);
    router.push("/saved-sets/");
  };

  // --- Results, in the order they show ---

  const highlightQuery = extractInfoFromSearchQuery(searchInput).searchTitle;
  const visibleMediaItems = expandedSections.has("media")
    ? filteredMediaItems
    : filteredMediaItems.slice(0, SECTION_LIMIT);
  const visibleCollections = expandedSections.has("collections")
    ? filteredCollections
    : filteredCollections.slice(0, SECTION_LIMIT);
  const visibleSavedSets = expandedSections.has("saved")
    ? filteredSavedSets
    : filteredSavedSets.slice(0, SECTION_LIMIT);
  const visibleCreators = expandedSections.has("creators")
    ? filteredCreators
    : filteredCreators.slice(0, SECTION_LIMIT);

  type ResultRow =
    | { kind: "setting"; entry: SettingsSearchEntry }
    | { kind: "media"; item: MediaItem }
    | { kind: "collection"; collection: CollectionItem }
    | { kind: "saved"; set: DBSavedItem }
    | { kind: "creator"; creator: MediuxCreatorInfo };
  const rows: ResultRow[] = [
    ...settingsResults.map((entry) => ({ kind: "setting" as const, entry })),
    ...visibleMediaItems.map((item) => ({ kind: "media" as const, item })),
    ...visibleCollections.map((collection) => ({ kind: "collection" as const, collection })),
    ...visibleSavedSets.map((set) => ({ kind: "saved" as const, set })),
    ...visibleCreators.map((creator) => ({ kind: "creator" as const, creator })),
  ];
  const mediaStart = settingsResults.length;
  const collectionsStart = mediaStart + visibleMediaItems.length;
  const savedStart = collectionsStart + visibleCollections.length;
  const creatorsStart = savedStart + visibleSavedSets.length;

  const openRow = (row: ResultRow) => {
    setIsExpanded(false);
    setFocusedIndex(-1);
    if (row.kind === "setting") handleSettingClick(row.entry);
    else if (row.kind === "media") handleMediaItemClick(row.item);
    else if (row.kind === "collection") handleCollectionClick(row.collection);
    else if (row.kind === "saved") handleSavedSetsClick(row.set);
    else handleCreatorClick(row.creator.username);
  };

  // Keyboard Navigation Handler
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Escape") {
      e.preventDefault();
      if (isExpanded) setIsExpanded(false);
      else inputRef.current?.blur();
      setFocusedIndex(-1);
      return;
    }
    if (!isExpanded || rows.length === 0) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      movedWithKeys.current = true;
      setFocusedIndex((prev) => (prev < rows.length - 1 ? prev + 1 : 0));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      movedWithKeys.current = true;
      setFocusedIndex((prev) => (prev > 0 ? prev - 1 : rows.length - 1));
    } else if (e.key === "Enter" && focusedIndex >= 0 && focusedIndex < rows.length) {
      e.preventDefault();
      openRow(rows[focusedIndex]);
    }
  };

  // Keep the row picked with the keyboard in view
  useEffect(() => {
    if (focusedIndex < 0 || !movedWithKeys.current) return;
    movedWithKeys.current = false;
    resultsRef.current?.querySelector(`[data-index="${focusedIndex}"]`)?.scrollIntoView({ block: "nearest" });
  }, [focusedIndex]);

  // A favorite creator's rank, 1 is the best, 0 when they aren't a favorite
  const favoriteRank = (username: string) =>
    favoriteCreators.findIndex((favorite) => favorite.toLowerCase() === username.toLowerCase()) + 1;

  const showAll = (section: string) => setExpandedSections((prev) => new Set(prev).add(section));

  const filteringPage = pageFilteredBySearch(pathname);
  const hasResults = rows.length > settingsResults.length;
  const showPanel = isExpanded && isSearching;

  return (
    <div className={cn("w-full", className)}>
      <div className="relative w-full sm:mx-auto sm:max-w-xl">
        {/* Search Input */}
        <div
          className={cn(
            "group flex h-10 items-center gap-2.5 rounded-full border px-3.5 transition-all duration-200",
            "border-border/70 bg-white/[0.04] hover:border-border",
            "focus-within:border-primary/70 focus-within:ring-4 focus-within:ring-primary/15"
          )}
        >
          {isLoading ? (
            <AuraSpinner size="sm" className="shrink-0 text-primary" />
          ) : (
            <Search className="h-4 w-4 shrink-0 text-muted-foreground transition-colors group-focus-within:text-primary" />
          )}
          <div className="relative flex h-full min-w-0 flex-1">
            <input
              ref={inputRef}
              type="text"
              role="combobox"
              aria-expanded={showPanel}
              aria-controls="search-results"
              aria-activedescendant={focusedIndex >= 0 ? `search-result-${focusedIndex}` : undefined}
              aria-label="Search"
              autoComplete="off"
              spellCheck={false}
              enterKeyHint="search"
              placeholder={showHint ? "" : placeholder}
              value={searchInput}
              onChange={handleInputChange}
              onFocus={handleInputFocus}
              onKeyDown={handleKeyDown}
              // 16px on phones, so Safari doesn't zoom in when it's focused
              // w-0 so it doesn't push the navbar wider than a phone's screen
              className="h-full w-0 min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-muted-foreground sm:text-sm"
            />
            {/* The placeholder on bigger screens, the word after Search slides up to the next one */}
            {showHint && (
              <span
                aria-hidden
                className="pointer-events-none absolute inset-0 flex min-w-0 items-center text-base text-muted-foreground sm:text-sm"
              >
                <span className="flex min-w-0 items-baseline gap-[0.25em]">
                  <span>Search</span>
                  <span className="inline-grid min-w-0 overflow-hidden">
                    <AnimatePresence initial={false}>
                      <motion.span
                        key={hintTick}
                        className="truncate [grid-area:1/1]"
                        initial={{ y: "100%", opacity: 0 }}
                        animate={{ y: 0, opacity: 1 }}
                        exit={{ y: "-100%", opacity: 0 }}
                        transition={{ duration: reduceMotion ? 0 : 0.4, ease: "easeInOut" }}
                      >
                        {hints[hintIndex]}
                      </motion.span>
                    </AnimatePresence>
                  </span>
                </span>
              </span>
            )}
          </div>
          {searchInput ? (
            <button
              type="button"
              className="-mr-1.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              aria-label="Clear search"
              onClick={() => {
                setSearchInput("");
                setSearchQuery("");
                clearAllResults();
                inputRef.current?.focus();
              }}
            >
              <X className="h-4 w-4" />
            </button>
          ) : (
            shortcutLabel && <Kbd className="hidden sm:inline-flex">{shortcutLabel}</Kbd>
          )}
        </div>

        {/* Expanded Results */}
        <AnimatePresence>
          {showPanel && (
            <motion.div
              ref={resultsRef}
              id="search-results"
              role="listbox"
              initial={{ opacity: 0, y: -6, scale: 0.98 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: -6, scale: 0.98 }}
              transition={{ duration: 0.15, ease: "easeOut" }}
              style={{ originY: 0, "--search-top": `${panelTop}px` } as React.CSSProperties}
              className={cn(
                "fixed inset-x-2 top-(--search-top) z-50 overflow-hidden rounded-2xl border border-border/70",
                "bg-background/95 shadow-2xl shadow-black/30 backdrop-blur-xl",
                // Under the search bar on bigger screens, wider than it when there's room
                "sm:absolute sm:inset-x-0 sm:top-full sm:mt-2 lg:right-auto lg:w-[max(100%,34rem)]"
              )}
            >
              {/* Result Types */}
              <div className="border-b border-border/60 px-3 py-2.5">
                {/* Two to a row on phones, so all four show */}
                <div className="grid grid-cols-2 gap-1.5 sm:flex sm:items-center">
                  {filterOrder
                    .filter((filterType) => filterType !== "collectionItem" || hasCollections)
                    .map((filterType) => {
                      const { label, Icon } = FILTER_LABELS[filterType];
                      const active = filters[filterType];
                      return (
                        <button
                          key={filterType}
                          type="button"
                          aria-pressed={active}
                          onMouseDown={(e) => e.preventDefault()}
                          onClick={() => toggleFilter(filterType)}
                          className={cn(
                            "inline-flex h-8 min-w-0 items-center justify-center gap-1.5 rounded-full px-3 text-xs font-medium ring-1 ring-inset transition-colors sm:h-7 sm:shrink-0",
                            active
                              ? "bg-primary/15 text-primary ring-primary/40"
                              : "text-muted-foreground ring-border hover:bg-muted/60 hover:text-foreground"
                          )}
                        >
                          {active ? (
                            <Check className="h-3.5 w-3.5 shrink-0" />
                          ) : (
                            <Icon className="h-3.5 w-3.5 shrink-0" />
                          )}
                          <span className="truncate">{label}</span>
                        </button>
                      );
                    })}
                </div>
                {filteringPage && (
                  <p className="mt-2 flex items-center gap-1.5 text-xs text-muted-foreground">
                    <ListFilter className="h-3.5 w-3.5 shrink-0" />
                    <span className="truncate">
                      Also filtering <span className="font-medium text-foreground">{filteringPage}</span>
                    </span>
                  </p>
                )}
              </div>

              <div className="max-h-[min(65vh,34rem)] overflow-y-auto overscroll-contain p-1.5">
                {/* Settings */}
                {settingsResults.length > 0 && (
                  <ResultSection icon={Settings} title="Settings" count={settingsResults.length}>
                    {settingsResults.map((entry, index) => (
                      <ResultRowLink
                        key={`setting-${entry.sectionId}-${entry.label}`}
                        index={index}
                        active={index === focusedIndex}
                        href={settingURL(entry)}
                        onHover={setFocusedIndex}
                        onOpen={() => openRow({ kind: "setting", entry })}
                        leading={
                          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                            <Settings className="h-4 w-4" />
                          </div>
                        }
                        title={<Highlight text={entry.label} query={highlightQuery} />}
                        subtitle={`${entry.sectionLabel} · ${entry.description}`}
                      />
                    ))}
                  </ResultSection>
                )}

                {isLoading && !hasResults ? (
                  <div className="space-y-1 p-1" aria-label="Searching">
                    {[0, 1, 2].map((i) => (
                      <div key={i} className="flex items-center gap-3 px-2 py-1.5">
                        <div className="h-12 w-8 shrink-0 animate-pulse rounded-md bg-muted" />
                        <div className="flex-1 space-y-2">
                          <div className="h-3 w-2/5 animate-pulse rounded bg-muted" />
                          <div className="h-2.5 w-1/4 animate-pulse rounded bg-muted/70" />
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <>
                    {/* Movies & Shows */}
                    {filteredMediaItems.length > 0 && (
                      <ResultSection
                        icon={Clapperboard}
                        title={mediaSectionTitle(filteredMediaItems)}
                        count={filteredMediaItems.length}
                      >
                        {visibleMediaItems.map((item, i) => {
                          const index = mediaStart + i;
                          const saved = (item.db_saved_sets?.length ?? 0) > 0;
                          return (
                            <ResultRowLink
                              key={`media-item-${item.library_title}-${item.rating_key}`}
                              index={index}
                              active={index === focusedIndex}
                              href="/media-item/"
                              onHover={setFocusedIndex}
                              onOpen={() => openRow({ kind: "media", item })}
                              leading={
                                <ResultPoster
                                  src={itemPoster(item.rating_key)}
                                  Icon={item.type === "movie" ? Film : Tv}
                                />
                              }
                              title={<Highlight text={item.title} query={highlightQuery} />}
                              subtitle={[item.year || null, item.library_title].filter(Boolean).join(" · ")}
                              trailing={
                                saved && (
                                  <span
                                    className="inline-flex items-center gap-1 rounded-full bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-500 sm:px-2"
                                    aria-label="Saved"
                                  >
                                    <Check className="h-3 w-3" />
                                    {/* Just the check on phones, so the title has room */}
                                    <span className="hidden sm:inline">Saved</span>
                                  </span>
                                )
                              }
                            />
                          );
                        })}
                        {visibleMediaItems.length < filteredMediaItems.length && (
                          <ShowAllButton count={filteredMediaItems.length} onClick={() => showAll("media")} />
                        )}
                      </ResultSection>
                    )}

                    {/* Collections */}
                    {filteredCollections.length > 0 && (
                      <ResultSection icon={Layers} title="Collections" count={filteredCollections.length}>
                        {visibleCollections.map((collection, i) => {
                          const index = collectionsStart + i;
                          return (
                            <ResultRowLink
                              key={`collection-${collection.library_title}-${collection.rating_key}`}
                              index={index}
                              active={index === focusedIndex}
                              href="/collection-item/"
                              onHover={setFocusedIndex}
                              onOpen={() => openRow({ kind: "collection", collection })}
                              leading={
                                <ResultPoster
                                  src={`/api/images/media/collection?rating_key=${collection.rating_key}&image_type=poster&index=${collection.index}`}
                                  Icon={Layers}
                                />
                              }
                              title={<Highlight text={collection.title} query={highlightQuery} />}
                              subtitle={[
                                `${collection.child_count} ${makePlural(collection.child_count, "movie")}`,
                                collection.library_title,
                              ]
                                .filter(Boolean)
                                .join(" · ")}
                            />
                          );
                        })}
                        {visibleCollections.length < filteredCollections.length && (
                          <ShowAllButton count={filteredCollections.length} onClick={() => showAll("collections")} />
                        )}
                      </ResultSection>
                    )}

                    {/* Saved Sets */}
                    {filteredSavedSets.length > 0 && (
                      <ResultSection icon={Bookmark} title="Saved Sets" count={filteredSavedSets.length}>
                        {visibleSavedSets.map((set, i) => {
                          const index = savedStart + i;
                          const sets =
                            set.poster_sets.length > 1
                              ? `${set.poster_sets.length} sets`
                              : `Set by ${set.poster_sets[0]?.creator ?? "unknown"}`;
                          return (
                            <ResultRowLink
                              key={`saved-set-${set.media_item.library_title}-${set.media_item.tmdb_id}`}
                              index={index}
                              active={index === focusedIndex}
                              href="/saved-sets/"
                              onHover={setFocusedIndex}
                              onOpen={() => openRow({ kind: "saved", set })}
                              leading={
                                <ResultPoster
                                  src={itemPoster(set.media_item.rating_key)}
                                  Icon={set.media_item.type === "movie" ? Film : Tv}
                                />
                              }
                              title={<Highlight text={set.media_item.title} query={highlightQuery} />}
                              subtitle={`${set.media_item.library_title} · ${sets}`}
                            />
                          );
                        })}
                        {visibleSavedSets.length < filteredSavedSets.length && (
                          <ShowAllButton count={filteredSavedSets.length} onClick={() => showAll("saved")} />
                        )}
                      </ResultSection>
                    )}

                    {/* MediUX Creators */}
                    {filteredCreators.length > 0 && (
                      <ResultSection icon={UserIcon} title="MediUX Creators" count={filteredCreators.length}>
                        {visibleCreators.map((creator, i) => {
                          const index = creatorsStart + i;
                          return (
                            <ResultRowLink
                              key={`creator-${creator.username}`}
                              index={index}
                              active={index === focusedIndex}
                              href={`/creator/${creator.username}`}
                              onHover={setFocusedIndex}
                              onOpen={() => openRow({ kind: "creator", creator })}
                              leading={<CreatorAvatar creator={creator} />}
                              title={<Highlight text={creator.username} query={highlightQuery} />}
                              subtitle={`${creator.total_sets ?? 0} ${creator.total_sets === 1 ? "set" : "sets"}`}
                              trailing={
                                <span className="flex items-center gap-1">
                                  {favoriteRank(creator.username) > 0 && (
                                    <span title={`Favorite creator #${favoriteRank(creator.username)}`}>
                                      <Star
                                        className="h-4 w-4 fill-yellow-400 text-yellow-400"
                                        aria-label={`Favorite creator #${favoriteRank(creator.username)}`}
                                      />
                                    </span>
                                  )}
                                  {creator.follow && (
                                    <span title="Followed on MediUX">
                                      <Heart
                                        className="h-4 w-4 fill-pink-500 text-pink-500"
                                        aria-label="Followed on MediUX"
                                      />
                                    </span>
                                  )}
                                  {creator.hide && (
                                    <span title="Hidden on MediUX">
                                      <EyeOff className="h-4 w-4 text-red-500" aria-label="Hidden on MediUX" />
                                    </span>
                                  )}
                                </span>
                              }
                            />
                          );
                        })}
                        {visibleCreators.length < filteredCreators.length && (
                          <ShowAllButton count={filteredCreators.length} onClick={() => showAll("creators")} />
                        )}
                      </ResultSection>
                    )}

                    {/* Nothing found */}
                    {!isLoading && !hasResults && settingsResults.length === 0 && (
                      <div className="flex flex-col items-center px-6 py-10 text-center">
                        <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-muted">
                          <Search className="h-5 w-5 text-muted-foreground" />
                        </div>
                        {error ? (
                          <p className="text-sm font-medium">Something went wrong searching for “{searchInput}”</p>
                        ) : (
                          <>
                            <p className="text-sm font-medium">No results for “{searchInput}”</p>
                            <p className="mt-1 text-xs text-muted-foreground">
                              Try a different spelling, or turn on more result types above.
                            </p>
                          </>
                        )}
                      </div>
                    )}

                    {error && (
                      <div className="p-2">
                        <ErrorMessage error={error} />
                      </div>
                    )}
                  </>
                )}
              </div>

              {/* Footer */}
              <div className="hidden items-center justify-between gap-4 border-t border-border/60 px-3 py-2 text-[11px] text-muted-foreground sm:flex">
                <div className="flex items-center gap-3">
                  <span className="flex items-center gap-1">
                    <Kbd>↑</Kbd>
                    <Kbd>↓</Kbd>
                    Move
                  </span>
                  <span className="flex items-center gap-1">
                    <Kbd>↵</Kbd>
                    Open
                  </span>
                  <span className="flex items-center gap-1">
                    <Kbd>esc</Kbd>
                    Close
                  </span>
                </div>
                {searchResultMediaItemLastUpdate > 0 && (
                  <span className="truncate">
                    Libraries updated {formatDateAndTime(searchResultMediaItemLastUpdate * 1000)}
                  </span>
                )}
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  );
}

// How many results each section shows before Show All
const SECTION_LIMIT = 5;

const FILTER_LABELS: Record<SearchTypeFilter, { label: string; Icon: LucideIcon }> = {
  mediaItem: { label: "Movies & Shows", Icon: Clapperboard },
  collectionItem: { label: "Collections", Icon: Layers },
  mediuxCreator: { label: "Creators", Icon: UserIcon },
  savedSets: { label: "Saved Sets", Icon: Bookmark },
};

// The page the search bar also filters, if it does
const pageFilteredBySearch = (pathname: string): string | null => {
  if (pathname.startsWith("/media-items")) return "Media Items";
  if (pathname.startsWith("/saved-sets")) return "Saved Sets";
  if (pathname.startsWith("/collections")) return "Collections";
  if (pathname.startsWith("/creator/")) return "this creator's sets";
  if (pathname.startsWith("/download-queue")) return "the Download Queue";
  if (pathname.startsWith("/logs")) return "Logs";
  return null;
};

const mediaSectionTitle = (items: MediaItem[]) => {
  const hasMovies = items.some((item) => item.type === "movie");
  const hasShows = items.some((item) => item.type !== "movie");
  if (hasMovies && hasShows) return "Movies & Shows";
  return hasMovies ? "Movies" : "Shows";
};

const escapeRegExp = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// Highlight shows the words of the search in the text
const Highlight: React.FC<{ text: string; query: string }> = ({ text, query }) => {
  const words = query.trim().split(/\s+/).filter(Boolean).map(escapeRegExp);
  if (words.length === 0) return <>{text}</>;
  const parts = text.split(new RegExp(`(${words.join("|")})`, "gi"));
  return (
    <>
      {parts.map((part, i) =>
        i % 2 === 1 ? (
          <mark key={i} className="bg-transparent font-semibold text-primary">
            {part}
          </mark>
        ) : (
          part
        )
      )}
    </>
  );
};

const Kbd: React.FC<{ children: React.ReactNode; className?: string }> = ({ children, className }) => (
  <kbd
    className={cn(
      "inline-flex h-5 min-w-5 items-center justify-center rounded border border-border/80 bg-muted/60 px-1 font-sans text-[10px] font-medium text-muted-foreground",
      className
    )}
  >
    {children}
  </kbd>
);

const ResultSection: React.FC<{ icon: LucideIcon; title: string; count: number; children: React.ReactNode }> = ({
  icon: Icon,
  title,
  count,
  children,
}) => (
  <div className="pb-1.5">
    <div className="flex items-center gap-2 px-2.5 pt-2.5 pb-1.5 text-[11px] font-semibold tracking-wider text-muted-foreground uppercase">
      <Icon className="h-3.5 w-3.5" />
      {title}
      <span className="rounded-full bg-muted px-1.5 py-px text-[10px] tabular-nums">{count}</span>
    </div>
    <div className="space-y-0.5">{children}</div>
  </div>
);

interface ResultRowLinkProps {
  index: number;
  active: boolean;
  href: string;
  onHover: (index: number) => void;
  onOpen: () => void;
  leading: React.ReactNode;
  title: React.ReactNode;
  subtitle: string;
  trailing?: React.ReactNode;
}

const ResultRowLink: React.FC<ResultRowLinkProps> = ({
  index,
  active,
  href,
  onHover,
  onOpen,
  leading,
  title,
  subtitle,
  trailing,
}) => (
  <Link
    href={href}
    id={`search-result-${index}`}
    role="option"
    aria-selected={active}
    data-index={index}
    onMouseMove={() => !active && onHover(index)}
    onClick={(e) => {
      e.preventDefault();
      onOpen();
    }}
    className={cn(
      "group/row flex items-center gap-3 rounded-xl px-2 py-1.5 transition-colors",
      active ? "bg-primary/10 ring-1 ring-inset ring-primary/30" : "hover:bg-muted/60"
    )}
  >
    {leading}
    <div className="min-w-0 flex-1">
      <div className="truncate text-sm font-medium">{title}</div>
      <div className="truncate text-xs text-muted-foreground">{subtitle}</div>
    </div>
    {trailing}
    <ChevronRight
      className={cn(
        "h-4 w-4 shrink-0 text-muted-foreground transition-opacity",
        active ? "opacity-100" : "opacity-0 group-hover/row:opacity-60"
      )}
    />
  </Link>
);

const itemPoster = (ratingKey: string) =>
  ratingKey ? `/api/images/media/item?rating_key=${ratingKey}&image_type=poster` : "";

// ResultPoster is a poster, or an icon when there's none
const ResultPoster: React.FC<{ src: string; Icon: LucideIcon }> = ({ src, Icon }) => {
  const [failed, setFailed] = useState(false);
  return (
    <div className="relative flex h-12 w-8 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted shadow-sm ring-1 ring-border/60">
      <Icon className="h-4 w-4 text-muted-foreground" />
      {src && !failed && (
        <Image
          src={src}
          alt=""
          fill
          className="object-cover"
          loading="lazy"
          unoptimized
          onError={() => setFailed(true)}
        />
      )}
    </div>
  );
};

const ShowAllButton: React.FC<{ count: number; onClick: () => void }> = ({ count, onClick }) => (
  <button
    type="button"
    // Stops the input losing focus, so the keys keep working
    onMouseDown={(e) => e.preventDefault()}
    onClick={onClick}
    className="w-full rounded-xl px-2.5 py-1.5 text-left text-xs font-medium text-primary transition-colors hover:bg-muted/60"
  >
    Show all {count}
  </button>
);

const CreatorAvatar: React.FC<{ creator: MediuxCreatorInfo }> = ({ creator }) => {
  const avatarSrc = creator.avatar
    ? `/api/images/mediux/avatar?avatar_id=${creator.avatar}`
    : `/api/images/mediux/avatar?username=${creator.username}`;
  return (
    <Avatar className="h-9 w-9 shrink-0 rounded-full ring-1 ring-border/60">
      <AvatarImage src={avatarSrc} />
      <AvatarFallback>
        <User className="h-4 w-4" />
      </AvatarFallback>
    </Avatar>
  );
};
