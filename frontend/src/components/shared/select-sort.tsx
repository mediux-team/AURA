import { ArrowUpDown } from "lucide-react";

import React from "react";

import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { cn } from "@/lib/cn";

export type SortOption = {
  value: string;
  label: string;
  ascIcon: React.ReactNode;
  descIcon: React.ReactNode;
  type: "string" | "number" | "date";
};

type SortControlProps = {
  options: SortOption[];
  sortOption: string;
  sortOrder: "asc" | "desc";
  setSortOption: (value: string) => void;
  setSortOrder: (order: "asc" | "desc") => void;
  label?: string;
  showLabel?: boolean;
  className?: string;
  compact?: boolean; // On a phone, the sort is an icon button
};

export const SortControl: React.FC<SortControlProps> = ({
  options,
  sortOption,
  sortOrder,
  setSortOption,
  setSortOrder,
  label = "Sort:",
  showLabel = true,
  className,
  compact = false,
}) => {
  const selected = options.find((opt) => opt.value === sortOption);

  return (
    <div className={cn("flex flex-row gap-2 items-center mb-2", className)}>
      {showLabel && <Label className="text-lg font-semibold mb-2 sm:mb-0 sm:mr-4">{label}</Label>}
      <Select
        onValueChange={(value) => {
          setSortOption(value);
          const newSelected = options.find((opt) => opt.value === value);
          if (newSelected?.type === "string") {
            setSortOrder("asc"); // A-Z for strings
          } else {
            setSortOrder("desc"); // High to low for number/date
          }
        }}
        value={sortOption}
      >
        <SelectTrigger
          aria-label={`Sort by ${selected?.label ?? ""}`}
          className={cn(
            "w-[180px] select-none",
            compact && "h-9 max-sm:w-9 max-sm:justify-center max-sm:px-0 max-sm:[&>svg:last-child]:hidden"
          )}
        >
          {compact && <ArrowUpDown className="h-4 w-4 sm:hidden" />}
          <span className={cn("truncate", compact && "max-sm:sr-only")}>
            <SelectValue placeholder="Sort By" />
          </span>
        </SelectTrigger>
        <SelectContent>
          {options.map((opt) => (
            <SelectItem className="cursor-pointer" key={opt.value} value={opt.value}>
              {opt.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {sortOption && selected && (
        <Button
          variant={compact ? "outline" : "ghost"}
          size="icon"
          aria-label={sortOrder === "asc" ? "Sorted ascending, reverse it" : "Sorted descending, reverse it"}
          className={cn("p-2 cursor-pointer", compact && "h-9 w-9")}
          onClick={() => setSortOrder(sortOrder === "asc" ? "desc" : "asc")}
        >
          {sortOrder === "asc" ? selected.ascIcon : selected.descIcon}
        </Button>
      )}
    </div>
  );
};
