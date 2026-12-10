import { GetHomeNewSets } from "@/services/home/get";
import { Search } from "lucide-react";

import { useCallback, useEffect, useRef, useState } from "react";
import { useNavigate, useSearchParams } from "react-router";

import { NewSetCard, NewSetsError } from "@/components/home/home-new-sets";
import { CustomPagination } from "@/components/shared/custom-pagination";
import {
  type ActiveFilter,
  ChoiceChips,
  FilterPanel,
  FilterSection,
  SegmentedControl,
} from "@/components/shared/filter-panel";
import { RefreshButton } from "@/components/shared/refresh-button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";

import { cn } from "@/lib/cn";
import { useHomeSectionsStore } from "@/lib/stores/page-store-home-sections";

import { useRefreshing } from "@/hooks/use-refreshing";

import type { HomeNewSets, HomeNewSetsQuery, HomeNewSetsScope } from "@/types/home";

const PER_PAGE = 48;
const GRID = "grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-8";

type SetType = NonNullable<HomeNewSetsQuery["type"]>;
type Sort = "newest" | "favorites";
type Library = "" | "missing";

const SCOPES: { value: HomeNewSetsScope; label: string }[] = [
  { value: "all", label: "Everything" },
  { value: "library", label: "Your Items" },
];

const SORTS: { value: Sort; label: string }[] = [
  { value: "newest", label: "Newest first" },
  { value: "favorites", label: "Favorites first" },
];

const TYPES: { value: Exclude<SetType, "">; label: string }[] = [
  { value: "movie", label: "Movies" },
  { value: "show", label: "Shows" },
  { value: "collection", label: "Collections" },
];

const LIBRARY_OPTIONS: { value: Exclude<Library, "">; label: string }[] = [
  { value: "missing", label: "Not in your library" },
];

// Every new set, or the ones for your items, with filters and pages
function NewSetsPageContent() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const scope: HomeNewSetsScope = searchParams.get("scope") === "library" ? "library" : "all";

  const [type, setType] = useState<SetType>("");
  const [library, setLibrary] = useState<Library>("");
  const [creatorText, setCreatorText] = useState("");
  const [creator, setCreator] = useState("");
  const [page, setPage] = useState(1);
  const [newSets, setNewSets] = useState<HomeNewSets | null>(null);
  // A change keeps the sets showing, dimmed, until the new ones are in
  const [loading, setLoading] = useState(false);
  const favoritesFirst = useHomeSectionsStore((state) => state.newSetsFavoritesFirst);
  const setFavoritesFirst = useHomeSectionsStore((state) => state.setNewSetsFavoritesFirst);
  const notInLibrary = scope === "all" && library === "missing"; // For the filter chip

  // The creator search waits for typing to stop
  useEffect(() => {
    const timer = setTimeout(() => {
      setCreator(creatorText.trim());
      setPage(1);
    }, 300);
    return () => clearTimeout(timer);
  }, [creatorText]);

  // The sets for each query, so switching between Everything and Your Items shows them right away
  const loaded = useRef(new Map<string, HomeNewSets>());
  const queryFor = useCallback(
    (forScope: HomeNewSetsScope, forPage: number): HomeNewSetsQuery => ({
      scope: forScope,
      type,
      not_in_library: forScope === "all" && library === "missing",
      creator,
      newest_first: !favoritesFirst,
      page: forPage,
      per_page: PER_PAGE,
    }),
    [type, library, creator, favoritesFirst]
  );

  // Only the last answer asked for is shown
  const requestRef = useRef(0);
  const load = useCallback(
    async (refresh = false) => {
      const request = ++requestRef.current;
      const query = queryFor(scope, page);
      const response = await GetHomeNewSets(refresh, query);
      if (response.status !== "error" && response.data) loaded.current.set(JSON.stringify(query), response.data);
      if (request !== requestRef.current) return true;
      setLoading(false);
      if (response.status === "error") {
        setNewSets({ days: 7, sets: [], error: response.error?.message || "Unknown error" });
        return false;
      }
      if (response.data) setNewSets(response.data);

      // Then the other scope's first page, in the background
      const other = queryFor(scope === "all" ? "library" : "all", 1);
      if (refresh || !loaded.current.has(JSON.stringify(other))) {
        void GetHomeNewSets(false, other).then((otherResponse) => {
          if (otherResponse.status !== "error" && otherResponse.data) {
            loaded.current.set(JSON.stringify(other), otherResponse.data);
          }
        });
      }
      return true;
    },
    [scope, page, queryFor]
  );

  // Sets already loaded show right away and are checked again, others keep the shown ones dimmed until they come
  useEffect(() => {
    const kept = loaded.current.get(JSON.stringify(queryFor(scope, page)));
    if (kept) setNewSets(kept);
    else setLoading(true);
    void load();
  }, [load, queryFor, scope, page]);

  const [refreshing, refresh] = useRefreshing(() => load(true), {
    title: "Loading the latest",
    doneTitle: "New Sets are up to date",
    errorTitle: "Could not load the latest",
    detail: "Read from MediUX right away",
  });

  // Every change goes back to the first page
  const apply =
    <T,>(set: (value: T) => void) =>
    (value: T) => {
      set(value);
      setPage(1);
    };

  const setScope = (next: HomeNewSetsScope) => {
    setPage(1);
    // The page stays where it's scrolled to
    navigate(`/new-sets?scope=${next}`, { replace: true, preventScrollReset: true });
  };

  const activeFilters: ActiveFilter[] = [
    ...(type
      ? [{ key: "type", label: TYPES.find((o) => o.value === type)?.label ?? type, onRemove: () => apply(setType)("") }]
      : []),
    ...(notInLibrary ? [{ key: "library", label: "Not in your library", onRemove: () => apply(setLibrary)("") }] : []),
    ...(creator ? [{ key: "creator", label: `Creator: ${creator}`, onRemove: () => setCreatorText("") }] : []),
  ];

  const clearAll = () => {
    setType("");
    setLibrary("");
    setCreatorText("");
    setPage(1);
  };

  const total = newSets?.total ?? newSets?.sets.length ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / PER_PAGE));

  return (
    <div className="flex w-full flex-col items-center px-4 pt-4 pb-8 sm:px-10">
      {/* Every set, or the sets for your items */}
      <SegmentedControl
        ariaLabel="New Sets"
        options={SCOPES}
        value={scope}
        onChange={setScope}
        className="mb-4 w-80 max-sm:w-full"
      />

      {/* Sort & Filter, and how many sets */}
      <div className="mb-4 flex w-full items-center justify-between gap-3">
        <FilterPanel
          title="Sort & Filter"
          triggerLabel="Sort & Filter"
          activeFilters={activeFilters}
          onClearAll={clearAll}
          onReset={clearAll}
          resetLabel="Clear filters"
        >
          <FilterSection title="Sort by">
            <SegmentedControl
              ariaLabel="Sort by"
              options={SORTS}
              value={favoritesFirst ? "favorites" : "newest"}
              onChange={(sort) => apply(setFavoritesFirst)(sort === "favorites")}
            />
          </FilterSection>
          <FilterSection title="Type">
            <ChoiceChips options={TYPES} value={type} onChange={apply(setType)} anyLabel="All" />
          </FilterSection>
          {scope === "all" && (
            <FilterSection title="Library">
              <ChoiceChips options={LIBRARY_OPTIONS} value={library} onChange={apply(setLibrary)} anyLabel="Any" />
            </FilterSection>
          )}
          <FilterSection title="Creator">
            <div className="relative">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={creatorText}
                onChange={(e) => setCreatorText(e.target.value)}
                placeholder="Part of a username"
                aria-label="Creator"
                className="h-9 pl-8"
              />
            </div>
          </FilterSection>
        </FilterPanel>
        {newSets && !newSets.error && (
          <p className="text-sm text-muted-foreground tabular-nums">
            {total} {total === 1 ? "set" : "sets"} in the last {newSets.days} days
          </p>
        )}
      </div>

      {/* The sets */}
      <div className={cn("w-full", loading && newSets && "opacity-60 transition-opacity")}>
        {!newSets ? (
          <div className={GRID}>
            {Array.from({ length: 16 }, (_, i) => (
              <Skeleton key={i} className="aspect-[2/3] w-full rounded-xl" />
            ))}
          </div>
        ) : newSets.error ? (
          <NewSetsError error={newSets.error} />
        ) : newSets.sets.length === 0 ? (
          <p className="mt-6 text-center text-muted-foreground">No new sets with these filters</p>
        ) : (
          <>
            <div className={GRID}>
              {newSets.sets.map((set) => (
                <NewSetCard key={set.set_id} set={set} />
              ))}
            </div>
            <CustomPagination
              currentPage={page}
              totalPages={totalPages}
              setCurrentPage={setPage}
              scrollToTop={true}
              filterItemsLength={total}
              itemsPerPage={PER_PAGE}
            />
          </>
        )}
      </div>
      <RefreshButton onClick={() => void refresh()} refreshing={refreshing} />
    </div>
  );
}

export default NewSetsPageContent;
