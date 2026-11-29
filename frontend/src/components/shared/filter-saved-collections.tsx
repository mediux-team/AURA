import {
  type ActiveFilter,
  CheckList,
  FilterPanel,
  FilterSection,
  PerPageField,
  SectionAction,
  SegmentedControl,
  SortField,
  ToggleChips,
} from "@/components/shared/filter-panel";

import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useSavedCollectionsPageStore } from "@/lib/stores/page-store-saved-collections";

import {
  FILTER_AUTO_DOWNLOAD_OPTIONS,
  FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
  TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS,
  TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
} from "@/types/ui-options";

export const SAVED_COLLECTION_TYPE_OPTIONS = [
  { value: "collection_poster", label: "Poster" },
  { value: "collection_backdrop", label: "Backdrop" },
];

// FilterSavedCollections is the Sort & Filter panel of the Saved Collections tab
export function FilterSavedCollections({ libraries, creators }: { libraries: string[]; creators: string[] }) {
  const { searchQuery, setSearchQuery } = useSearchQueryStore();
  const {
    sortOption,
    setSortOption,
    sortOrder,
    setSortOrder,
    setCurrentPage,
    itemsPerPage,
    setItemsPerPage,
    filteredLibraries,
    setFilteredLibraries,
    filteredTypes,
    setFilteredTypes,
    filterAutoDownload,
    setFilterAutoDownload,
    filterOnServer,
    setFilterOnServer,
    filteredCreators,
    setFilteredCreators,
  } = useSavedCollectionsPageStore();

  // Every change goes back to the first page
  const apply =
    <T,>(set: (value: T) => void) =>
    (value: T) => {
      set(value);
      setCurrentPage(1);
    };

  const activeFilters: ActiveFilter[] = [
    ...(searchQuery ? [{ key: "search", label: `“${searchQuery}”`, onRemove: () => setSearchQuery("") }] : []),
    ...filteredLibraries.map((library) => ({
      key: `library-${library}`,
      label: library,
      onRemove: () => apply(setFilteredLibraries)(filteredLibraries.filter((l) => l !== library)),
    })),
    ...filteredTypes.map((type) => ({
      key: `type-${type}`,
      label: SAVED_COLLECTION_TYPE_OPTIONS.find((o) => o.value === type)?.label ?? type,
      onRemove: () => apply(setFilteredTypes)(filteredTypes.filter((t) => t !== type)),
    })),
    ...(filterAutoDownload
      ? [
          {
            key: "auto-download",
            label: FILTER_AUTO_DOWNLOAD_OPTIONS.find((o) => o.value === filterAutoDownload)?.label ?? "",
            onRemove: () => apply(setFilterAutoDownload)(""),
          },
        ]
      : []),
    ...(filterOnServer
      ? [
          {
            key: "on-server",
            label: FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS.find((o) => o.value === filterOnServer)?.label ?? "",
            onRemove: () => apply(setFilterOnServer)(""),
          },
        ]
      : []),
    ...filteredCreators.map((creator) => ({
      key: `creator-${creator}`,
      label: creator,
      onRemove: () => apply(setFilteredCreators)(filteredCreators.filter((c) => c !== creator)),
    })),
  ];

  const clearAll = () => {
    setSearchQuery("");
    setFilteredLibraries([]);
    setFilteredTypes([]);
    setFilterAutoDownload("");
    setFilterOnServer("");
    setFilteredCreators([]);
    setCurrentPage(1);
  };

  return (
    <FilterPanel
      title="Sort & Filter"
      triggerLabel="Sort & Filter"
      activeFilters={activeFilters}
      onClearAll={clearAll}
      onReset={clearAll}
      resetLabel="Clear filters"
    >
      <FilterSection title="Sort by">
        <SortField
          options={[
            { value: "date_downloaded", label: "Date downloaded", type: "date" },
            { value: "title", label: "Title", type: "string" },
            { value: "library", label: "Library", type: "string" },
          ]}
          sortOption={sortOption}
          sortOrder={sortOrder}
          onSortOptionChange={setSortOption}
          onSortOrderChange={setSortOrder}
        />
      </FilterSection>

      <FilterSection title="Per page">
        <PerPageField value={itemsPerPage} onChange={apply(setItemsPerPage)} />
      </FilterSection>

      {libraries.length > 1 && (
        <FilterSection
          title="Libraries"
          action={
            filteredLibraries.length > 0 && (
              <SectionAction onClick={() => apply(setFilteredLibraries)([])}>Show all</SectionAction>
            )
          }
        >
          <ToggleChips
            options={libraries.map((library) => ({ value: library, label: library }))}
            values={filteredLibraries}
            onChange={apply(setFilteredLibraries)}
          />
        </FilterSection>
      )}

      <FilterSection
        title="Image types"
        action={
          filteredTypes.length > 0 && (
            <SectionAction onClick={() => apply(setFilteredTypes)([])}>Show all</SectionAction>
          )
        }
        hint="Collections with any of the picked types."
      >
        <ToggleChips
          options={SAVED_COLLECTION_TYPE_OPTIONS}
          values={filteredTypes}
          onChange={apply(setFilteredTypes)}
        />
      </FilterSection>

      <FilterSection title="Auto-download">
        <SegmentedControl
          ariaLabel="Auto-download"
          options={[
            { value: "" as TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS, label: "Any" },
            { value: "on" as TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS, label: "On" },
            { value: "off" as TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS, label: "Off" },
          ]}
          value={filterAutoDownload}
          onChange={apply(setFilterAutoDownload)}
        />
      </FilterSection>

      <FilterSection title="On the media server">
        <SegmentedControl
          ariaLabel="On the media server"
          options={[
            { value: "" as TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS, label: "Any" },
            { value: "true" as TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS, label: "On server" },
            { value: "false" as TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS, label: "Not on server" },
          ]}
          value={filterOnServer}
          onChange={apply(setFilterOnServer)}
        />
      </FilterSection>

      {creators.length > 0 && (
        <FilterSection
          title={filteredCreators.length > 0 ? `Creators · ${filteredCreators.length}` : "Creators"}
          action={
            filteredCreators.length > 0 && (
              <SectionAction onClick={() => apply(setFilteredCreators)([])}>Show all</SectionAction>
            )
          }
          hint={filteredCreators.length === 0 ? "Showing every creator." : undefined}
        >
          <CheckList
            options={[...creators].sort((a, b) => a.localeCompare(b)).map((c) => ({ value: c, label: c }))}
            selected={filteredCreators}
            onChange={apply(setFilteredCreators)}
            searchPlaceholder="Search creators"
          />
        </FilterSection>
      )}
    </FilterPanel>
  );
}
