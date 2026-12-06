"use client";

import { makePlural } from "@/helper/make_plural";
import { mediuxCreatorURL, useMediuxSiteLink } from "@/helper/mediux-links";
import { ReturnErrorMessage } from "@/services/api-error-return";
import {
  type CreatorSetsQuery,
  type CreatorSets_Response,
  type CreatorTab,
  type CreatorTabCounts,
  GetCreatorSets,
} from "@/services/mediux/creator-sets";
import { GetFollowedAndHiddenCreators } from "@/services/mediux/get-followed-hidden-creators";
import { ExternalLink, EyeOff, Heart } from "lucide-react";

import { memo, useEffect, useMemo, useRef, useState } from "react";

import { useParams } from "next/navigation";

import { RenderBoxsetDisplay, RenderShowAndCollectionDisplay } from "@/components/shared/boxset-display";
import { CustomPagination } from "@/components/shared/custom-pagination";
import { ErrorMessage } from "@/components/shared/error-message";
import { FilterCreator } from "@/components/shared/filter-creator";
import { LoadTimingBadge } from "@/components/shared/load-timing-badge";
import Loader from "@/components/shared/loader";
import { MediuxLink } from "@/components/shared/mediux-link";
import { RefreshButton } from "@/components/shared/refresh-button";
import { ResponsiveGrid } from "@/components/shared/responsive-grid";
import { Avatar, AvatarImage } from "@/components/ui/avatar";

import { cn } from "@/lib/cn";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";
import { useCreatorPageStore } from "@/lib/stores/page-store-creator";

import { useImageTheme } from "@/hooks/use-image-theme";
import { useFirstPageOnSearch, usePagedLoad } from "@/hooks/use-paged-load";
import { usePinned } from "@/hooks/use-pinned";
import { useRefreshing } from "@/hooks/use-refreshing";

import type { MediuxCreatorInfo } from "@/types/mediux/mediux-creator-follow-hide";
import type { TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS } from "@/types/ui-options";

// The order tabs are shown in, and picked in when a tab has no sets
// The short label is for a phone
const TABS: { value: CreatorTab; label: string; short: string; count: keyof CreatorTabCounts }[] = [
  { value: "showSets", label: "Show Sets", short: "Shows", count: "show_sets" },
  { value: "movieSets", label: "Movie Sets", short: "Movies", count: "movie_sets" },
  { value: "collectionSets", label: "Collection Sets", short: "Collections", count: "collection_sets" },
  { value: "boxSets", label: "Box Sets", short: "Box Sets", count: "box_sets" },
];
// With these filters a box set's download window hides the items already saved from the creator
const HIDE_SAVED_FILTERS: TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS[] = ["notInDB", "otherSetInDB", "upgradeAvailable"];
// Only a selected library has pages
const hasPages = (q: CreatorSetsQuery) => !!q.library;

const TAB_PICK_ORDER: CreatorTab[] = ["boxSets", "showSets", "movieSets", "collectionSets"];
const countFor = (counts: CreatorTabCounts, tab: CreatorTab) => counts[TABS.find((t) => t.value === tab)!.count];

// A creator's sets, matched, filtered, sorted and paged by aura
export default function CreatorPage() {
  const { username: usernameParam } = useParams();
  const username = String(usernameParam);
  // The toolbar is clear until it's pinned under the navbar, then it's frosted like the navbar
  const toolbarRef = useRef<HTMLDivElement>(null);
  const toolbarPinned = usePinned(toolbarRef);

  // The page takes its main colour from the creator's avatar, or keeps its own without one
  useImageTheme(username ? [`/api/images/mediux/avatar?username=${username}`] : []);

  const { searchQuery, setSearchQuery } = useSearchQueryStore();
  const {
    currentPage,
    setCurrentPage,
    itemsPerPage,
    setItemsPerPage,
    sortOption,
    setSortOption,
    sortOrder,
    setSortOrder,
    lastLibrary,
    setLastLibrary,
  } = useCreatorPageStore();
  const hasHydrated = useCreatorPageStore((state) => state.hasHydrated);

  const [library, setLibrary] = useState("");
  const [activeTab, setActiveTab] = useState<CreatorTab>("boxSets");
  const [filterInDB, setFilterInDB] = useState<TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS>("");

  const { shown, loading, error, timing, load, prefetch } = usePagedLoad(
    GetCreatorSets,
    "Could not load the sets",
    setCurrentPage,
    hasPages,
    true
  );
  // Get the creator's sets from MediUX again
  const [refreshing, handleRefresh] = useRefreshing(() => load(query, true), {
    title: `Loading ${username}'s sets`,
    doneTitle: `${username}'s sets loaded`,
    errorTitle: `Could not load ${username}'s sets`,
    detail: "From MediUX",
  });
  const data = shown?.data ?? null;

  // The creator page only sorts by title or date updated
  useEffect(() => {
    if (!hasHydrated) return;
    if (sortOption !== "title" && sortOption !== "dateLastUpdate") {
      setSortOption("dateLastUpdate");
      setSortOrder("desc");
    }
  }, [hasHydrated, sortOption, setSortOption, setSortOrder]);

  const query = useMemo<CreatorSetsQuery>(
    () => ({
      username,
      library,
      tab: activeTab,
      search: library ? searchQuery : "",
      inDB: filterInDB,
      sort: sortOption,
      order: sortOrder,
      page: currentPage,
      perPage: itemsPerPage,
    }),
    [username, library, activeTab, searchQuery, filterInDB, sortOption, sortOrder, currentPage, itemsPerPage]
  );

  useEffect(() => {
    if (!hasHydrated) return;
    if (query.sort !== "title" && query.sort !== "dateLastUpdate") return;
    void load(query);
  }, [hasHydrated, query, load]);

  useFirstPageOnSearch(searchQuery, setCurrentPage);

  // The other tabs' first pages are loaded ahead, so switching to one is quick
  useEffect(() => {
    if (!shown || loading || !library || shown.query !== query) return;
    for (const tab of TABS) {
      if (tab.value !== activeTab && countFor(shown.data.counts, tab.value) > 0) {
        void prefetch({ ...query, tab: tab.value, page: 1 });
      }
    }
  }, [shown, loading, library, query, activeTab, prefetch]);

  // When the tab has no sets for this library, show the first tab that does
  useEffect(() => {
    if (!shown || loading || !library) return;
    if (shown.query.library !== library || shown.query.tab !== activeTab) return;
    if (countFor(shown.data.counts, activeTab) > 0) return;
    const next = TAB_PICK_ORDER.find((tab) => countFor(shown.data.counts, tab) > 0);
    if (next) {
      setActiveTab(next);
      setCurrentPage(1);
    }
  }, [shown, loading, library, activeTab, setCurrentPage]);

  // Opens a library's sets, on the tab with the most important sets first
  const openLibrary = (title: string) => {
    setLibrary(title);
    setActiveTab("boxSets");
    setCurrentPage(1);
    setFilterInDB("");
    setSearchQuery("");
  };
  const selectLibrary = (title: string) => {
    if (title === library) return;
    setLastLibrary(title);
    openLibrary(title);
  };

  // Open the library picked last, or the one with the most sets
  useEffect(() => {
    if (library || !shown || shown.query.username !== username || shown.query.library) return;
    const libraries = shown.data.libraries.filter((section) => section.sets > 0);
    if (libraries.length === 0) return;
    const remembered = libraries.find((section) => section.title === lastLibrary);
    const mostSets = libraries.reduce((best, section) => (section.sets > best.sets ? section : best));
    openLibrary((remembered ?? mostSets).title);
    // openLibrary only sets state
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [library, shown, username, lastLibrary]);

  const favoriteCreators = useUserPreferencesStore((state) => state.favoriteCreators);
  const [avatarStatus, setAvatarStatus] = useState<"idle" | "loading" | "loaded" | "error">("idle");

  // The creators you follow and hide on MediUX
  const [followedHidden, setFollowedHidden] = useState<MediuxCreatorInfo[]>([]);
  useEffect(() => {
    let cancelled = false;
    void GetFollowedAndHiddenCreators().then((response) => {
      if (!cancelled) setFollowedHidden(response.data?.creators ?? []);
    });
    return () => {
      cancelled = true;
    };
  }, []);
  const sameName = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();
  const followState = followedHidden.find((creator) => sameName(creator.username, username));
  // The rank auto download uses, hidden creators aren't ranked
  const favoriteRank = followState?.hide
    ? 0
    : favoriteCreators
        .filter((name) => !followedHidden.some((creator) => creator.hide && sameName(creator.username, name)))
        .findIndex((name) => sameName(name, username)) + 1;
  // The creators ranked above this one, like Auto Upgrade ranks them: favorites, then followed, without hidden ones
  const higherRankedCreators = useMemo(() => {
    const same = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();
    const hidden = (name: string) => followedHidden.some((creator) => creator.hide && same(creator.username, name));
    const ranked = [
      ...favoriteCreators,
      ...followedHidden.filter((creator) => creator.follow).map((creator) => creator.username),
    ].filter((name, i, all) => !hidden(name) && all.findIndex((other) => same(other, name)) === i);
    const own = ranked.findIndex((name) => same(name, username));
    return own === -1 ? ranked : ranked.slice(0, own);
  }, [favoriteCreators, followedHidden, username]);
  const mediuxSiteLink = useMediuxSiteLink();

  const totals = data?.totals;
  const totalSets = totals ? totals.show_sets + totals.movie_sets + totals.collection_sets + totals.box_sets : 0;
  const hasSets = totalSets > 0;
  const librariesWithSets = data?.libraries.filter((section) => section.sets > 0) ?? [];
  const libraryLoaded = !!library && shown?.query.library === library;
  const libraryHasSets = !!data && libraryLoaded && TABS.some((tab) => countFor(data.counts, tab.value) > 0);
  const shownTabs = data && libraryLoaded ? TABS.filter((tab) => countFor(data.counts, tab.value) > 0) : [];

  return (
    <div className="flex flex-col px-4 pb-20 sm:px-8">
      {/* Profile */}
      <div className="flex items-center gap-4 pt-6 pb-5 sm:gap-5 sm:pt-10 sm:pb-8">
        {/* Only when the creator has an avatar */}
        <Avatar
          className={cn(
            "h-16 w-16 shrink-0 rounded-2xl shadow-lg shadow-black/30 ring-1 ring-white/10 sm:h-20 sm:w-20",
            avatarStatus !== "loaded" && "hidden"
          )}
        >
          <AvatarImage src={`/api/images/mediux/avatar?username=${username}`} onLoadingStatusChange={setAvatarStatus} />
        </Avatar>
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <h1 className="truncate text-2xl font-bold tracking-tight sm:text-3xl">{username}</h1>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-sm text-muted-foreground">
            {hasSets && (
              <span>
                {totalSets.toLocaleString()} {makePlural(totalSets, "set")}
                {librariesWithSets.length > 0 &&
                  ` in ${librariesWithSets.length} ${librariesWithSets.length === 1 ? "library" : "libraries"}`}
              </span>
            )}
            {favoriteRank > 0 && (
              <span className="inline-flex h-6 items-center rounded-full bg-amber-400/15 px-2.5 text-xs font-medium text-amber-300">
                Favorite #{favoriteRank}
              </span>
            )}
            {followState?.follow && !followState.hide && (
              <span className="inline-flex h-6 items-center gap-1 rounded-full bg-pink-500/15 px-2.5 text-xs font-medium text-pink-300">
                <Heart className="h-3 w-3 fill-current" />
                Following
              </span>
            )}
            {followState?.hide && (
              <span className="inline-flex h-6 items-center gap-1 rounded-full bg-secondary px-2.5 text-xs font-medium text-muted-foreground">
                <EyeOff className="h-3 w-3" />
                Hidden on <MediuxLink />
              </span>
            )}
            <a
              href={mediuxCreatorURL(mediuxSiteLink, username)}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 font-medium text-foreground/80 hover:text-foreground hover:underline"
            >
              MediUX profile
              <ExternalLink className="h-3.5 w-3.5" />
            </a>
          </div>
          <LoadTimingBadge
            label="Creator"
            startedAt={timing.startedAt}
            finishedAt={timing.finishedAt}
            urlMatch="/api/mediux/sets/creator"
          />
        </div>
      </div>

      {/* First load, while the sets are fetched from MediUX */}
      {!data && !error && (
        <div className="flex justify-center mt-4">
          <Loader message={`Loading sets for ${username}`} />
        </div>
      )}

      {error && !data && (
        <div className="flex justify-center">
          <ErrorMessage error={error} />
        </div>
      )}

      {data && !hasSets && (
        <div className="flex justify-center mt-4">
          <ErrorMessage error={ReturnErrorMessage<string>(`No sets found for ${username}`)} />
        </div>
      )}

      {data && hasSets && (
        <>
          {/* Toolbar, it stays under the navbar while the sets scroll */}
          <div
            ref={toolbarRef}
            className={cn(
              "sticky top-(--navbar-height) z-30 -mx-4 mb-6 border-b px-4 py-3 transition-[background-color,border-color] duration-200 sm:-mx-8 sm:px-8",
              toolbarPinned ? "border-border/60 bg-background/75 backdrop-blur-xl" : "border-transparent"
            )}
          >
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
              {/* The tabs, they scroll sideways on a phone */}
              <div className="min-w-0 flex-1 overflow-x-auto scrollbar-hide">
                {shownTabs.length > 0 && (
                  <div role="tablist" className="flex gap-1 rounded-lg bg-secondary/60 p-1 sm:inline-flex">
                    {shownTabs.map((tab) => {
                      const active = activeTab === tab.value;
                      return (
                        <button
                          key={tab.value}
                          type="button"
                          role="tab"
                          aria-selected={active}
                          className={cn(
                            "inline-flex h-8 flex-1 cursor-pointer items-center justify-center gap-1.5 whitespace-nowrap rounded-md px-2.5 text-sm font-medium transition-colors sm:flex-none sm:px-3",
                            active
                              ? "bg-[var(--primary-dynamic)] text-primary-foreground shadow-sm"
                              : "text-muted-foreground hover:text-foreground"
                          )}
                          onClick={() => {
                            if (active) return;
                            setActiveTab(tab.value);
                            setCurrentPage(1);
                          }}
                        >
                          <span className="sm:hidden">{tab.short}</span>
                          <span className="max-sm:hidden">{tab.label}</span>
                          <span
                            className={cn(
                              "text-xs tabular-nums",
                              active ? "text-primary-foreground/75" : "text-muted-foreground/70"
                            )}
                          >
                            {countFor(data.counts, tab.value).toLocaleString()}
                          </span>
                        </button>
                      );
                    })}
                  </div>
                )}
              </div>

              {/* Library, sort and filters, on their own line on a phone */}
              <FilterCreator
                className="shrink-0 max-sm:w-full"
                libraries={librariesWithSets}
                library={library}
                selectLibrary={selectLibrary}
                filterInDB={filterInDB}
                setFilterInDB={setFilterInDB}
                sortOption={sortOption}
                setSortOption={setSortOption}
                sortOrder={sortOrder}
                setSortOrder={setSortOrder}
                setCurrentPage={setCurrentPage}
                itemsPerPage={itemsPerPage}
                setItemsPerPage={setItemsPerPage}
              />
            </div>
          </div>

          {!libraryLoaded ? (
            <div className="flex justify-center mt-4">
              <Loader message={library ? `Matching sets to ${library}` : `Loading sets for ${username}`} />
            </div>
          ) : !libraryHasSets ? (
            <div className="flex justify-center mt-8">
              <ErrorMessage
                error={ReturnErrorMessage<string>(
                  `No sets found in ${library} library${
                    filterInDB === "inDB"
                      ? " that are saved from this creator"
                      : filterInDB === "notInDB"
                        ? " that are missing from your database"
                        : filterInDB === "otherSetInDB"
                          ? " that are saved from other creators"
                          : filterInDB === "upgradeAvailable"
                            ? " that can upgrade sets from lower ranked creators"
                            : filterInDB === "missingTypes"
                              ? " with image types you haven't downloaded"
                              : filterInDB === "updatedSinceDownload"
                                ? " updated since you downloaded them"
                                : ""
                  }${searchQuery ? ` for search query "${searchQuery}"` : ""}`
                )}
              />
            </div>
          ) : (
            <>
              <div className={cn(loading && "opacity-60 transition-opacity")}>
                <CreatorSetsList
                  data={data}
                  hideSaved={HIDE_SAVED_FILTERS.includes(filterInDB)}
                  higherRankedCreators={higherRankedCreators}
                  hideHigherRanked={filterInDB === "upgradeAvailable"}
                />
              </div>

              {/* Pagination */}
              <CustomPagination
                currentPage={data.page}
                totalPages={data.total_pages}
                setCurrentPage={setCurrentPage}
                scrollToTop={true}
                filterItemsLength={data.total}
                itemsPerPage={data.per_page}
              />
            </>
          )}
        </>
      )}

      {/* Refresh Button */}
      <RefreshButton onClick={() => void handleRefresh()} refreshing={refreshing} />
    </div>
  );
}

// The page's sets, only drawn again when the sets change, not when a tab is picked or a page is loading
const CreatorSetsList = memo(function CreatorSetsList({
  data,
  hideSaved,
  higherRankedCreators,
  hideHigherRanked,
}: {
  data: CreatorSets_Response;
  hideSaved: boolean;
  higherRankedCreators: string[];
  hideHigherRanked: boolean;
}) {
  const includedItems = data.included_items ?? {};
  if (data.tab === "movieSets") {
    return (
      <ResponsiveGrid size="regular" className="gap-4 max-sm:grid-cols-1">
        {data.sets.map((set) => (
          <RenderShowAndCollectionDisplay key={set.id} set={set} includedItems={includedItems} card tile />
        ))}
      </ResponsiveGrid>
    );
  }
  if (data.tab === "boxSets") {
    return (
      <div className="flex flex-col gap-4">
        {data.boxsets.map((boxset) => (
          <RenderBoxsetDisplay
            key={`${boxset.id}-boxset`}
            includedItems={includedItems}
            set={boxset}
            hideSavedDefault={hideSaved}
            higherRankedCreators={higherRankedCreators}
            hideHigherRankedDefault={hideHigherRanked}
          />
        ))}
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-4">
      {data.sets.map((set) => (
        <RenderShowAndCollectionDisplay key={`${set.id}-${data.tab}`} set={set} includedItems={includedItems} card />
      ))}
    </div>
  );
});
