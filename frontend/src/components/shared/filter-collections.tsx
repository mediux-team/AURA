"use client";

import {
  type ActiveFilter,
  FilterPanel,
  FilterSection,
  PerPageField,
  SectionAction,
  SortField,
  ToggleChips,
} from "@/components/shared/filter-panel";

import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";

type CollectionsFilterProps = {
  // Filtering
  librarySections: string[];
  filteredLibraries: string[];
  setFilteredLibraries: (libs: string[]) => void;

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

export function FilterCollections({
  librarySections,
  filteredLibraries,
  setFilteredLibraries,
  sortOption,
  setSortOption,
  sortOrder,
  setSortOrder,
  setCurrentPage,
  itemsPerPage,
  setItemsPerPage,
}: CollectionsFilterProps) {
  const { searchQuery, setSearchQuery } = useSearchQueryStore();

  const changeLibraries = (libraries: string[]) => {
    setFilteredLibraries(libraries);
    setCurrentPage(1);
  };

  const activeFilters: ActiveFilter[] = [
    ...(searchQuery ? [{ key: "search", label: `“${searchQuery}”`, onRemove: () => setSearchQuery("") }] : []),
    ...filteredLibraries.map((library) => ({
      key: `library-${library}`,
      label: library,
      onRemove: () => changeLibraries(filteredLibraries.filter((l) => l !== library)),
    })),
  ];

  const clearAll = () => {
    setSearchQuery("");
    changeLibraries([]);
  };

  return (
    <FilterPanel
      title="Sort & Filter"
      triggerLabel="Sort & Filter"
      className="justify-center"
      activeFilters={activeFilters}
      onClearAll={clearAll}
      onReset={clearAll}
      resetLabel="Clear filters"
    >
      <FilterSection title="Sort by">
        <SortField
          options={[
            { value: "title", label: "Title", type: "string" },
            { value: "numberOfItems", label: "Number of movies", type: "number" },
          ]}
          sortOption={sortOption}
          sortOrder={sortOrder}
          onSortOptionChange={setSortOption}
          onSortOrderChange={setSortOrder}
        />
      </FilterSection>

      <FilterSection title="Per page">
        <PerPageField
          value={itemsPerPage}
          onChange={(n) => {
            setItemsPerPage(n);
            setCurrentPage(1);
          }}
        />
      </FilterSection>

      {librarySections.length > 1 && (
        <FilterSection
          title="Libraries"
          action={
            filteredLibraries.length > 0 && <SectionAction onClick={() => changeLibraries([])}>Show all</SectionAction>
          }
          hint={filteredLibraries.length === 0 ? "Showing every library." : undefined}
        >
          <ToggleChips
            options={librarySections.map((library) => ({ value: library, label: library }))}
            values={filteredLibraries}
            onChange={changeLibraries}
          />
        </FilterSection>
      )}
    </FilterPanel>
  );
}
