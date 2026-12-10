import { makePlural } from "@/helper/make_plural";

import { Link } from "react-router";

import { formatNumber, formatPercent } from "@/components/statistics/format";
import { StatTile } from "@/components/statistics/sections";

import { cn } from "@/lib/cn";
import { useHasCollections } from "@/lib/stores/global-store-onboarding";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useHomePageStore } from "@/lib/stores/page-store-home";

import type { HomeStats as HomeStatsData } from "@/types/home";
import type {
  TYPE_HOME_PAGE_FILTER_HAS_SETS_AVAILABLE_OPTIONS,
  TYPE_HOME_PAGE_FILTER_IN_DB_OPTIONS,
} from "@/types/ui-options";

// Media Items with only these filters on, so its count matches what was clicked
export function showMediaItems(
  filterInDB: TYPE_HOME_PAGE_FILTER_IN_DB_OPTIONS,
  hasSetsAvailable: TYPE_HOME_PAGE_FILTER_HAS_SETS_AVAILABLE_OPTIONS = ""
) {
  useSearchQueryStore.getState().setSearchQuery("");
  const store = useHomePageStore.getState();
  store.setCurrentPage(1);
  store.setFilteredLibraries([]);
  store.setFilterIgnored("");
  store.setHasSetsAvailableFilter(hasSetsAvailable);
  store.setFilterWatching(false);
  store.setFilterWithoutTMDB(false);
  store.setFilterInDB(filterInDB);
}

// The numbers at the top of the Home page, each opening the page with more
export function HomeStats({ stats }: { stats: HomeStatsData }) {
  const hasCollections = useHasCollections();
  const itemsWithoutSets = Math.max(0, stats.items - stats.items_with_sets);
  const tiles: { href: string; label: string; value: string; detail: string; onClick?: () => void }[] = [
    {
      href: "/media-items",
      label: "Items with sets",
      value: formatPercent(stats.items_with_sets, stats.items),
      detail: `${formatNumber(stats.items_with_sets)} of ${formatNumber(stats.items)} movies and shows`,
      onClick: () => showMediaItems("inDB"),
    },
    {
      href: "/media-items",
      label: "Items without sets",
      value: formatNumber(itemsWithoutSets),
      detail: `${formatPercent(itemsWithoutSets, stats.items)} of movies and shows have no saved set`,
      onClick: () => showMediaItems("notInDB"),
    },
    {
      href: "/saved-items?tab=sets",
      label: "Saved sets",
      value: formatNumber(stats.saved_sets),
      detail: `On ${formatNumber(stats.items_with_sets)} ${makePlural(stats.items_with_sets, "item")}`,
    },
    ...(hasCollections
      ? [
          {
            href: "/saved-items?tab=collections",
            label: "Saved collections",
            value: formatNumber(stats.saved_collections),
            detail: "With their own images",
          },
        ]
      : []),
  ];

  return (
    <div className={cn("grid grid-cols-2 gap-3", tiles.length === 4 ? "lg:grid-cols-4" : "lg:grid-cols-3")}>
      {tiles.map((tile) => (
        <Link
          key={tile.label}
          to={tile.href}
          onClick={tile.onClick}
          className="grid rounded-lg outline-none transition hover:brightness-125 focus-visible:ring-2 focus-visible:ring-[var(--primary-dynamic)]"
        >
          <StatTile label={tile.label} value={tile.value} detail={tile.detail} />
        </Link>
      ))}
    </div>
  );
}
