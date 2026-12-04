"use client";

import type { CreatorLibrary } from "@/services/mediux/creator-sets";

import { ChoiceChips, FilterPanel, FilterSection, PerPageField, SortField } from "@/components/shared/filter-panel";

import { CREATOR_PAGE_FILTER_IN_DB_OPTIONS, TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS } from "@/types/ui-options";

type CreatorFilterProps = {
  className?: string;
  libraries: CreatorLibrary[];
  library: string;
  selectLibrary: (title: string) => void;
  filterInDB: TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS;
  setFilterInDB: (filter: TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS) => void;
  sortOption: string;
  setSortOption: (option: "title" | "dateLastUpdate") => void;
  sortOrder: "asc" | "desc";
  setSortOrder: (order: "asc" | "desc") => void;
  setCurrentPage: (page: number) => void;
  itemsPerPage: number;
  setItemsPerPage: (num: number) => void;
};

// The Sort & Filter panel of a creator's page, like the Media Items page's
export function FilterCreator({
  className,
  libraries,
  library,
  selectLibrary,
  filterInDB,
  setFilterInDB,
  sortOption,
  setSortOption,
  sortOrder,
  setSortOrder,
  setCurrentPage,
  itemsPerPage,
  setItemsPerPage,
}: CreatorFilterProps) {
  const changeInDB = (value: TYPE_CREATOR_PAGE_FILTER_IN_DB_OPTIONS) => {
    setFilterInDB(value);
    setCurrentPage(1);
  };

  // Back to the default sort, items per page and filter. The library stays.
  const resetToDefaults = () => {
    setSortOption("dateLastUpdate");
    setSortOrder("desc");
    setItemsPerPage(20);
    changeInDB("");
  };

  const activeFilters = filterInDB
    ? [
        {
          key: "in-db",
          label: CREATOR_PAGE_FILTER_IN_DB_OPTIONS.find((o) => o.value === filterInDB)?.label ?? filterInDB,
          onRemove: () => changeInDB(""),
        },
      ]
    : [];

  return (
    <FilterPanel
      title="Sort & Filter"
      triggerLabel={library ? `${library} · Sort & Filter` : "Sort & Filter"}
      className={className}
      triggerClassName="max-sm:flex-1"
      activeFilters={activeFilters}
      onClearAll={() => changeInDB("")}
      onReset={resetToDefaults}
      resetLabel="Reset to defaults"
    >
      {libraries.length > 0 && (
        <FilterSection title="Library">
          <ChoiceChips
            options={libraries.map((section) => ({ value: section.title, label: section.title, count: section.sets }))}
            value={library}
            onChange={selectLibrary}
          />
        </FilterSection>
      )}

      <FilterSection title="Sort by">
        <SortField
          options={[
            { value: "dateLastUpdate", label: "Date updated", type: "date" },
            { value: "title", label: "Title", type: "string" },
          ]}
          sortOption={sortOption}
          sortOrder={sortOrder}
          onSortOptionChange={(value) => setSortOption(value as "title" | "dateLastUpdate")}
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

      <FilterSection title="Sets">
        <ChoiceChips
          anyLabel="Any"
          options={CREATOR_PAGE_FILTER_IN_DB_OPTIONS}
          value={filterInDB}
          onChange={changeInDB}
        />
      </FilterSection>
    </FilterPanel>
  );
}
