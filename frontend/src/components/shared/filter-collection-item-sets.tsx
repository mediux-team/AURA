"use client";

import { FilterPanel, FilterSection, SwitchRow } from "@/components/shared/filter-panel";
import { MediuxLink } from "@/components/shared/mediux-link";

type CollectionItemFilterProps = {
  hiddenCount: number;
  showHiddenCreators: boolean;
  handleShowHiddenCreators: (val: boolean) => void;
};

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;

export function CollectionItemFilter({
  hiddenCount,
  showHiddenCreators,
  handleShowHiddenCreators,
}: CollectionItemFilterProps) {
  // Hiding the hidden creators is on unless they're shown
  const activeFilters =
    !showHiddenCreators && hiddenCount > 0
      ? [
          {
            key: "hidden-creators",
            label: `Hiding ${plural(hiddenCount, "creator")}`,
            onRemove: () => handleShowHiddenCreators(true),
          },
        ]
      : [];

  return (
    <FilterPanel activeFilters={activeFilters} onClearAll={() => handleShowHiddenCreators(true)}>
      <FilterSection title="Creators">
        {hiddenCount > 0 ? (
          <SwitchRow
            label="Show hidden creators"
            description={
              <>
                Sets from {plural(hiddenCount, "creator")} you&apos;ve hidden on <MediuxLink />.
              </>
            }
            checked={showHiddenCreators}
            onCheckedChange={handleShowHiddenCreators}
          />
        ) : (
          <p className="text-sm text-muted-foreground">None of these sets are from creators you&apos;ve hidden.</p>
        )}
      </FilterSection>
    </FilterPanel>
  );
}
