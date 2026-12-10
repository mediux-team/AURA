import { subscribeToDownloadQueue } from "@/services/downloads/queue-stream";
import { GetHome, GetHomeNewSets } from "@/services/home/get";
import { SlidersHorizontal } from "lucide-react";

import { type ReactNode, useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router";

import { AutoDownloadCard, HomeActivityList } from "@/components/home/home-activity";
import { CarouselArrows } from "@/components/home/home-carousel";
import { FavoritesFirstSwitch, HomeNewSets } from "@/components/home/home-new-sets";
import { HomeRecentlyAdded } from "@/components/home/home-recently-added";
import { HomeStats, showMediaItems } from "@/components/home/home-stats";
import { ErrorMessage } from "@/components/shared/error-message";
import { SegmentedControl } from "@/components/shared/filter-panel";
import { MediuxLink } from "@/components/shared/mediux-link";
import { RefreshButton } from "@/components/shared/refresh-button";
import { Button } from "@/components/ui/button";
import type { CarouselApi } from "@/components/ui/carousel";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";

import { cn } from "@/lib/cn";
import { useHomeDataStore } from "@/lib/stores/page-store-home-data";
import { type HomeSection, useHomeSectionsStore } from "@/lib/stores/page-store-home-sections";

import { useRefreshing } from "@/hooks/use-refreshing";

import type { APIResponse } from "@/types/api/api-response";
import type { HomeNewSets as HomeNewSetsData, HomeNewSetsScope } from "@/types/home";

// The sections, in the order they're shown
const SECTIONS: { id: HomeSection; label: string }[] = [
  { id: "stats", label: "Numbers" },
  { id: "new_sets", label: "New Sets" },
  { id: "recently_added", label: "Recently Added with No Saved Set" },
  { id: "activity", label: "Recent Activity" },
];

// How long after a download finishes the page loads again, so a burst of downloads loads it once
const RELOAD_DELAY_MS = 2000;

const NEW_SETS_SCOPES: { value: HomeNewSetsScope; label: string }[] = [
  { value: "all", label: "Everything" },
  { value: "library", label: "Your Items" },
];

// A section's title, with what's beside it
function SectionHeader({
  title,
  href,
  onClick,
  description,
  action,
}: {
  title: string;
  href?: string;
  onClick?: () => void;
  description?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="mb-3 flex flex-wrap items-end justify-between gap-3">
      <div className="min-w-0">
        <h2 className="text-lg font-semibold">
          {href ? (
            <Link to={href} onClick={onClick} className="transition-colors hover:text-primary">
              {title}
            </Link>
          ) : (
            title
          )}
        </h2>
        {description && <p className="text-sm text-muted-foreground">{description}</p>}
      </div>
      {action}
    </div>
  );
}

// The Dashboard: the numbers, new sets for your items, what was added lately, and what was downloaded lately
export default function DashboardPage() {
  // The last results are shown right away, and replaced as each request comes back
  const home = useHomeDataStore((state) => state.home);
  const setHome = useHomeDataStore((state) => state.setHome);
  const newSets = useHomeDataStore((state) => state.newSets);
  const setNewSets = useHomeDataStore((state) => state.setNewSets);
  const [error, setError] = useState<APIResponse<unknown> | null>(null);
  const [newSetsApi, setNewSetsApi] = useState<CarouselApi>();
  const [recentApi, setRecentApi] = useState<CarouselApi>();

  const hiddenSections = useHomeSectionsStore((state) => state.hiddenSections);
  const setSectionHidden = useHomeSectionsStore((state) => state.setSectionHidden);
  const shown = (section: HomeSection) => !hiddenSections.includes(section);
  const newSetsScope = useHomeSectionsStore((state) => state.newSetsScope);
  const setNewSetsScope = useHomeSectionsStore((state) => state.setNewSetsScope);
  const favoritesFirst = useHomeSectionsStore((state) => state.newSetsFavoritesFirst);
  // An answer for a scope or order that's no longer picked is dropped
  const newSetsView = `${newSetsScope}|${favoritesFirst}`;
  const viewRef = useRef({ scope: newSetsScope, favoritesFirst, key: newSetsView });
  viewRef.current = { scope: newSetsScope, favoritesFirst, key: newSetsView };

  const loadHome = useCallback(async () => {
    const response = await GetHome();
    if (response.status === "error") {
      setError(response);
      return false;
    }
    setError(null);
    if (response.data) setHome(response.data);
    return true;
  }, [setHome]);

  // Each scope and order's sets, so switching shows them right away
  const newSetsByView = useRef(new Map<string, HomeNewSetsData>());
  const fetchNewSets = useCallback(async (scope: HomeNewSetsScope, favoritesFirst: boolean, refresh: boolean) => {
    const response = await GetHomeNewSets(refresh, { scope, newest_first: !favoritesFirst });
    if (response.status === "error") {
      return { days: 7, sets: [], error: response.error?.message || "Unknown error" } as HomeNewSetsData;
    }
    if (response.data) newSetsByView.current.set(`${scope}|${favoritesFirst}`, response.data);
    return response.data ?? null;
  }, []);

  const loadNewSets = useCallback(
    async (refresh = false) => {
      const view = viewRef.current;
      const data = await fetchNewSets(view.scope, view.favoritesFirst, refresh);
      if (view.key !== viewRef.current.key) return true;
      setNewSetsLoading(false);
      if (data) setNewSets(data);
      if (data?.error) return false;

      // Then the other scope, in the background
      const other: HomeNewSetsScope = view.scope === "all" ? "library" : "all";
      if (refresh || !newSetsByView.current.has(`${other}|${view.favoritesFirst}`)) {
        void fetchNewSets(other, view.favoritesFirst, false);
      }
      return true;
    },
    [setNewSets, fetchNewSets]
  );

  // Both load at once, each section shows as soon as its request comes back
  const load = useCallback(() => {
    void loadHome();
    void loadNewSets();
  }, [loadHome, loadNewSets]);

  useEffect(() => {
    load();
  }, [load]);

  // Another scope or order shows its own sets right away when they're loaded, and are checked again.
  // When they aren't, the shown ones stay, dimmed, until they come.
  const [loadedView, setLoadedView] = useState(newSetsView);
  const [newSetsLoading, setNewSetsLoading] = useState(false);
  const startAgain = useRef(false);
  useEffect(() => {
    if (newSetsView === loadedView) return;
    setLoadedView(newSetsView);
    startAgain.current = true;
    const kept = newSetsByView.current.get(newSetsView);
    if (kept) setNewSets(kept);
    else setNewSetsLoading(true);
    void loadNewSets();
  }, [newSetsView, loadedView, setNewSets, loadNewSets]);
  // The other scope's sets start at the beginning
  useEffect(() => {
    if (!startAgain.current || newSetsLoading) return;
    startAgain.current = false;
    newSetsApi?.scrollTo(0, true);
  }, [newSets, newSetsLoading, newSetsApi]);

  // Refresh reads New Sets from MediUX now, instead of the copy kept for 10 minutes
  const [refreshing, refresh] = useRefreshing(
    async () => (await Promise.all([loadHome(), loadNewSets(true)])).every(Boolean),
    {
      title: "Loading the latest",
      doneTitle: "Dashboard is up to date",
      errorTitle: "Could not load the latest",
      detail: "New Sets read from MediUX right away",
    }
  );

  // Load again when downloads finish, for Recent Activity and the numbers
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const reload = () => {
      clearTimeout(timer);
      timer = setTimeout(load, RELOAD_DELAY_MS);
    };
    const unsubscribe = subscribeToDownloadQueue({ onJobFinished: reload });
    return () => {
      clearTimeout(timer);
      unsubscribe();
    };
  }, [load]);

  if (error && !home) {
    return (
      <div className="px-4 pt-4 sm:px-10">
        <ErrorMessage error={error} />
      </div>
    );
  }

  const customize = (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="outline" size="sm" className="h-8">
          <SlidersHorizontal className="h-3.5 w-3.5" />
          Customize
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuLabel>Show on Dashboard</DropdownMenuLabel>
        <DropdownMenuSeparator />
        {SECTIONS.map((section) => (
          <DropdownMenuCheckboxItem
            key={section.id}
            checked={shown(section.id)}
            onCheckedChange={(checked) => setSectionHidden(section.id, !checked)}
            onSelect={(e) => e.preventDefault()}
          >
            {section.label}
          </DropdownMenuCheckboxItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );

  return (
    <div className="w-full px-4 pt-4 pb-8 sm:px-10">
      <div className="flex flex-col gap-8">
        {/* Title and the sections shown */}
        <div className="flex items-center justify-between gap-3">
          <h1 className="text-2xl font-semibold">Dashboard</h1>
          {customize}
        </div>
        {error && <ErrorMessage error={error} />}

        {SECTIONS.every((section) => !shown(section.id)) && (
          <p className="text-sm text-muted-foreground">
            Every section is hidden. Use <span className="font-medium text-foreground">Customize</span> to show them
            again, or browse your libraries on{" "}
            <Link to="/media-items" className="text-primary hover:underline">
              Media Items
            </Link>
            .
          </p>
        )}

        {/* The numbers */}
        {shown("stats") &&
          (home ? (
            <HomeStats stats={home.stats} />
          ) : (
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
              {Array.from({ length: 4 }, (_, i) => (
                <Skeleton key={i} className="h-[92px] rounded-lg" />
              ))}
            </div>
          ))}

        {/* New sets for your items, or every new set */}
        {shown("new_sets") && (
          <section>
            <SectionHeader
              title={newSetsScope === "all" ? "New Sets on MediUX" : "New Sets for Your Items"}
              href={`/new-sets?scope=${newSetsScope}`}
              description={
                <>
                  {/* The same for both scopes, so switching doesn't move the controls */}
                  Made or updated on <MediuxLink /> in the last {newSets?.days ?? 7} days.{" "}
                  {favoritesFirst ? "Favorite creators first." : "Newest first."}
                </>
              }
              action={
                <div className="flex flex-wrap items-center gap-3">
                  <FavoritesFirstSwitch />
                  <SegmentedControl
                    options={NEW_SETS_SCOPES}
                    value={newSetsScope}
                    onChange={setNewSetsScope}
                    ariaLabel="New Sets to show"
                    className="w-52"
                  />
                  <Link
                    to={`/new-sets?scope=${newSetsScope}`}
                    className="text-sm whitespace-nowrap text-muted-foreground hover:text-foreground hover:underline"
                  >
                    See all
                  </Link>
                  {newSets && newSets.sets.length > 0 && <CarouselArrows api={newSetsApi} />}
                </div>
              }
            />
            {newSets ? (
              <div className={cn(newSetsLoading && "opacity-60 transition-opacity")}>
                <HomeNewSets newSets={newSets} setApi={setNewSetsApi} />
              </div>
            ) : (
              <div className="flex gap-2 overflow-hidden">
                {Array.from({ length: 8 }, (_, i) => (
                  <Skeleton
                    key={i}
                    className="aspect-[2/3] w-1/2 shrink-0 rounded-xl sm:w-1/3 md:w-1/4 lg:w-1/5 xl:w-1/6 2xl:w-1/8"
                  />
                ))}
              </div>
            )}
          </section>
        )}

        {/* What was added to the media server lately */}
        {shown("recently_added") && (
          <section>
            <SectionHeader
              title="Recently Added with No Saved Set"
              href="/media-items"
              onClick={() => showMediaItems("notInDB", "hasSetsAvailable")}
              description={
                <>
                  New on your media server, or with new episodes, and with sets on <MediuxLink /> to choose from.
                </>
              }
              action={home && home.recently_added.length > 0 ? <CarouselArrows api={recentApi} /> : undefined}
            />
            {home ? (
              <HomeRecentlyAdded recentlyAdded={home.recently_added} setApi={setRecentApi} />
            ) : (
              <div className="flex gap-2 overflow-hidden">
                {Array.from({ length: 8 }, (_, i) => (
                  <Skeleton
                    key={i}
                    className="aspect-[2/3] w-1/2 shrink-0 rounded-xl sm:w-1/3 md:w-1/4 lg:w-1/5 xl:w-1/6 2xl:w-1/8"
                  />
                ))}
              </div>
            )}
          </section>
        )}

        {/* What was downloaded lately */}
        {shown("activity") && (
          <section>
            <SectionHeader
              title="Recent Activity"
              action={
                <Link
                  to="/download-queue"
                  className="text-sm text-muted-foreground hover:text-foreground hover:underline"
                >
                  Download Queue
                </Link>
              }
            />
            {home ? (
              <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
                <div className="lg:col-span-1">
                  <AutoDownloadCard autoDownload={home.auto_download} onRan={() => void loadHome()} />
                </div>
                <div className="rounded-lg border bg-card px-4 py-1.5 lg:col-span-2">
                  <HomeActivityList activity={home.activity} />
                </div>
              </div>
            ) : (
              <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
                <Skeleton className="h-64 rounded-lg" />
                <Skeleton className="h-64 rounded-lg lg:col-span-2" />
              </div>
            )}
          </section>
        )}
      </div>
      {/* Gets the latest, with New Sets read from MediUX right away */}
      <RefreshButton onClick={() => void refresh()} refreshing={refreshing} />
    </div>
  );
}
