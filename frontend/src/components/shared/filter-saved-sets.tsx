import {
  type ActiveFilter,
  CheckList,
  FilterPanel,
  FilterSection,
  PerPageField,
  SectionAction,
  SegmentedControl,
  SortField,
  SwitchRow,
  ToggleChips,
} from "@/components/shared/filter-panel";

import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";

import {
  FILTER_AUTO_DOWNLOAD_OPTIONS,
  FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
  TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS,
  TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS,
} from "@/types/ui-options";

type SavedSetsFilterProps = {
  getSectionSummaries: () => { title?: string; type?: string }[];
  librarySectionsLoaded: boolean;
  filteredLibraries: string[];
  setFilteredLibraries: (libs: string[]) => void;

  typeOptions: { label: string; value: string }[];
  filteredTypes: string[];
  setFilteredTypes: (types: string[]) => void;

  filterAutoDownload: TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS;
  setFilterAutoDownload: (val: TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS) => void;

  filterCreatorOptions: string[];
  filteredCreators: string[];
  setFilteredCreators: (creators: string[]) => void;

  filterMultiSetOnly: boolean;
  setFilterMultiSetOnly: (val: boolean) => void;

  filterMediaItemOnServer: TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS;
  setFilterMediaItemOnServer: (val: TYPE_FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS) => void;

  searchTMDBID?: string;
  searchLibrary?: string;
  searchYear?: number;
  searchTitle?: string;

  // Sorting
  sortOption: string;
  setSortOption: (option: string) => void;
  sortOrder: "asc" | "desc";
  setSortOrder: (order: "asc" | "desc") => void;

  // Items Per Page
  setCurrentPage: (page: number) => void;
  itemsPerPage: number;
  setItemsPerPage: (num: number) => void;
};

// The creator option for sets without one
const NO_CREATOR = "|||no-creator|||";

export function FilterSavedSets({
  getSectionSummaries,
  librarySectionsLoaded,
  filteredLibraries,
  setFilteredLibraries,
  typeOptions,
  filteredTypes,
  setFilteredTypes,
  filterAutoDownload,
  setFilterAutoDownload,

  filterCreatorOptions,
  filteredCreators,
  setFilteredCreators,
  filterMultiSetOnly,
  setFilterMultiSetOnly,
  filterMediaItemOnServer,
  setFilterMediaItemOnServer,

  sortOption,
  setSortOption,
  sortOrder,
  setSortOrder,

  setCurrentPage,
  itemsPerPage,
  setItemsPerPage,
}: SavedSetsFilterProps) {
  const { searchQuery, setSearchQuery } = useSearchQueryStore();

  // Every change goes back to the first page
  const apply =
    <T,>(set: (value: T) => void) =>
    (value: T) => {
      set(value);
      setCurrentPage(1);
    };

  const libraries = librarySectionsLoaded
    ? [...new Set(getSectionSummaries().map((section) => section.title || "Unknown Library"))]
    : [];
  const creatorLabel = (creator: string) => (creator === NO_CREATOR ? "No creator" : creator);
  const typeLabel = (type: string) => typeOptions.find((o) => o.value === type)?.label ?? type;

  const activeFilters: ActiveFilter[] = [
    ...(searchQuery ? [{ key: "search", label: `“${searchQuery}”`, onRemove: () => setSearchQuery("") }] : []),
    ...filteredLibraries.map((library) => ({
      key: `library-${library}`,
      label: library,
      onRemove: () => apply(setFilteredLibraries)(filteredLibraries.filter((l) => l !== library)),
    })),
    ...filteredTypes.map((type) => ({
      key: `type-${type}`,
      label: typeLabel(type),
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
    ...(filterMediaItemOnServer
      ? [
          {
            key: "on-server",
            label: FILTER_MEDIA_ITEM_ON_SERVER_OPTIONS.find((o) => o.value === filterMediaItemOnServer)?.label ?? "",
            onRemove: () => apply(setFilterMediaItemOnServer)(""),
          },
        ]
      : []),
    ...(filterMultiSetOnly
      ? [{ key: "multi-set", label: "Multi set only", onRemove: () => apply(setFilterMultiSetOnly)(false) }]
      : []),
    ...filteredCreators.map((creator) => ({
      key: `creator-${creator}`,
      label: creatorLabel(creator),
      onRemove: () => apply(setFilteredCreators)(filteredCreators.filter((c) => c !== creator)),
    })),
  ];

  const clearAll = () => {
    setSearchQuery("");
    setFilteredLibraries([]);
    setFilteredTypes([]);
    setFilterAutoDownload("");
    setFilterMediaItemOnServer("");
    setFilterMultiSetOnly(false);
    setFilteredCreators([]);
    setCurrentPage(1);
  };

  const creatorOptions = [
    ...(filterCreatorOptions.includes(NO_CREATOR) ? [{ value: NO_CREATOR, label: "No creator" }] : []),
    ...filterCreatorOptions
      .filter((creator) => creator !== NO_CREATOR)
      .sort((a, b) => a.localeCompare(b))
      .map((creator) => ({ value: creator, label: creator })),
  ];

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
            { value: "year", label: "Year", type: "number" },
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
        hint="Sets with any of the picked types."
      >
        <ToggleChips options={typeOptions} values={filteredTypes} onChange={apply(setFilteredTypes)} />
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
          value={filterMediaItemOnServer}
          onChange={apply(setFilterMediaItemOnServer)}
        />
      </FilterSection>

      <FilterSection title="Sets">
        <SwitchRow
          label="Multi set only"
          description="Only items with more than one saved set."
          checked={filterMultiSetOnly}
          onCheckedChange={apply(setFilterMultiSetOnly)}
        />
      </FilterSection>

      {creatorOptions.length > 0 && (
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
            options={creatorOptions}
            selected={filteredCreators}
            onChange={apply(setFilteredCreators)}
            searchPlaceholder="Search creators"
          />
        </FilterSection>
      )}
    </FilterPanel>
  );
}
