"use client";

import { useMemo } from "react";

import {
  type ActiveFilter,
  CheckList,
  FilterPanel,
  FilterSection,
  PerPageField,
  SectionAction,
  ToggleChips,
} from "@/components/shared/filter-panel";

const levelsOptions = [
  { label: "Trace", value: "trace" },
  { label: "Debug", value: "debug" },
  { label: "Info", value: "info" },
  { label: "Warning", value: "warn" },
  { label: "Error", value: "error" },
];

const statusOptions = [
  { label: "Success", value: "success" },
  { label: "Warning", value: "warn" },
  { label: "Error", value: "error" },
];

type LogsFilterProps = {
  levelsFilter: string[];
  setLevelsFilter: (levels: string[]) => void;

  statusFilter: string[];
  setStatusFilter: (status: string[]) => void;

  actionsOptions: Record<string, { label: string; section: string }>;
  actionsFilter: string[];
  setActionsFilter: (actions: string[]) => void;

  setCurrentPage: (page: number) => void;
  itemsPerPage: number;
  setItemsPerPage: (num: number) => void;
};

// The level, status and action filters that are on, as chips
const logsActiveFilters = ({
  levelsFilter,
  setLevelsFilter,
  statusFilter,
  setStatusFilter,
  actionsOptions,
  actionsFilter,
  setActionsFilter,
  setCurrentPage,
}: LogsFilterProps): { filters: ActiveFilter[]; clearAll: () => void } => ({
  filters: [
    ...levelsFilter.map((level) => ({
      key: `level-${level}`,
      label: `Level: ${levelsOptions.find((o) => o.value === level)?.label ?? level}`,
      onRemove: () => {
        setLevelsFilter(levelsFilter.filter((l) => l !== level));
        setCurrentPage(1);
      },
    })),
    ...statusFilter.map((status) => ({
      key: `status-${status}`,
      label: `Status: ${statusOptions.find((o) => o.value === status)?.label ?? status}`,
      onRemove: () => {
        setStatusFilter(statusFilter.filter((s) => s !== status));
        setCurrentPage(1);
      },
    })),
    ...actionsFilter.map((action) => ({
      key: `action-${action}`,
      label: actionsOptions[action]?.label ?? action,
      onRemove: () => {
        setActionsFilter(actionsFilter.filter((a) => a !== action));
        setCurrentPage(1);
      },
    })),
  ],
  clearAll: () => {
    setLevelsFilter([]);
    setStatusFilter([]);
    setActionsFilter([]);
    setCurrentPage(1);
  },
});

export function FilterLogs(props: LogsFilterProps) {
  const {
    levelsFilter,
    setLevelsFilter,
    statusFilter,
    setStatusFilter,
    actionsOptions,
    actionsFilter,
    setActionsFilter,
    setCurrentPage,
    itemsPerPage,
    setItemsPerPage,
  } = props;
  const { filters, clearAll } = logsActiveFilters(props);

  const actionOptions = useMemo(
    () =>
      Object.entries(actionsOptions)
        .map(([path, info]) => ({ value: path, label: info.label, group: info.section.replace(/_/g, " ") }))
        .sort((a, b) => a.group.localeCompare(b.group) || a.label.localeCompare(b.label)),
    [actionsOptions]
  );

  const apply =
    <T,>(set: (value: T) => void) =>
    (value: T) => {
      set(value);
      setCurrentPage(1);
    };

  return (
    <FilterPanel
      title="View & Filter"
      triggerLabel="View & Filter"
      activeFilters={filters}
      onClearAll={clearAll}
      onReset={clearAll}
      resetLabel="Clear filters"
    >
      <FilterSection title="Per page">
        <PerPageField value={itemsPerPage} onChange={apply(setItemsPerPage)} />
      </FilterSection>

      <FilterSection
        title="Levels"
        action={
          levelsFilter.length > 0 && <SectionAction onClick={() => apply(setLevelsFilter)([])}>Show all</SectionAction>
        }
        hint={levelsFilter.length === 0 ? "Showing every level." : undefined}
      >
        <ToggleChips options={levelsOptions} values={levelsFilter} onChange={apply(setLevelsFilter)} />
      </FilterSection>

      <FilterSection
        title="Status"
        action={
          statusFilter.length > 0 && <SectionAction onClick={() => apply(setStatusFilter)([])}>Show all</SectionAction>
        }
        hint={statusFilter.length === 0 ? "Showing every status." : undefined}
      >
        <ToggleChips options={statusOptions} values={statusFilter} onChange={apply(setStatusFilter)} />
      </FilterSection>

      <FilterSection
        title={actionsFilter.length > 0 ? `Actions · ${actionsFilter.length}` : "Actions"}
        action={
          actionsFilter.length > 0 && (
            <SectionAction onClick={() => apply(setActionsFilter)([])}>Show all</SectionAction>
          )
        }
        hint={actionsFilter.length === 0 ? "Showing every action." : undefined}
      >
        <CheckList
          options={actionOptions}
          selected={actionsFilter}
          onChange={apply(setActionsFilter)}
          searchPlaceholder="Search actions"
        />
      </FilterSection>
    </FilterPanel>
  );
}
