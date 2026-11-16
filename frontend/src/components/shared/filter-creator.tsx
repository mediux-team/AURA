"use client";

import type { CreatorLibrary } from "@/services/mediux/creator-sets";
import {
  ArrowDownAZ,
  ArrowDownZA,
  Check,
  ClockArrowDown,
  ClockArrowUp,
  Filter,
  RotateCcw,
  SortDescIcon,
} from "lucide-react";

import { useState } from "react";

import { SelectItemsPerPage } from "@/components/shared/select-items-per-page";
import { SortControl } from "@/components/shared/select-sort";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";

import { cn } from "@/lib/cn";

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

// The Sort & Filter window of a creator's page, like the Home page's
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
  const [modalOpen, setModalOpen] = useState(false);
  const [resetDefaultsFeedback, setResetDefaultsFeedback] = useState(false);

  const numberOfActiveFilters = filterInDB !== "" ? 1 : 0;

  // Back to the default sort, items per page and filter. The library stays.
  const handleResetToDefaults = () => {
    setSortOption("dateLastUpdate");
    setSortOrder("desc");
    setItemsPerPage(20);
    setFilterInDB("");
    setCurrentPage(1);
    setResetDefaultsFeedback(true);
    setTimeout(() => setResetDefaultsFeedback(false), 2000);
  };

  return (
    <Dialog open={modalOpen} onOpenChange={setModalOpen}>
      <DialogTrigger asChild>
        <Button
          variant="outline"
          className={cn("min-w-0", numberOfActiveFilters > 0 && "ring-1 ring-primary ring-offset-1", className)}
        >
          <SortDescIcon className="h-5 w-5" />
          <span className="truncate">
            {library ? `${library} · ` : ""}Sort & Filter {numberOfActiveFilters > 0 && `(${numberOfActiveFilters})`}
          </span>
          <Filter className="h-5 w-5" />
        </Button>
      </DialogTrigger>
      <DialogContent
        className={cn("z-50", "max-h-[80vh] overflow-y-auto", "sm:max-w-[700px]", "border border-primary")}
      >
        <DialogHeader>
          <DialogTitle>Sort & Filter</DialogTitle>
          <DialogDescription>Use the options below to sort and filter the creator&apos;s sets.</DialogDescription>
        </DialogHeader>
        <Separator className="my-1 w-full" />

        <div className="flex-grow space-y-4 overflow-y-auto px-4">
          {/* Sort */}
          <div className="flex items-center justify-center">
            <Label className="text-lg font-semibold">Sort</Label>
          </div>
          <Separator className="my-2 w-full" />
          <SortControl
            options={[
              {
                value: "dateLastUpdate",
                label: "Date Updated",
                ascIcon: <ClockArrowUp />,
                descIcon: <ClockArrowDown />,
                type: "date",
              },
              {
                value: "title",
                label: "Title",
                ascIcon: <ArrowDownAZ />,
                descIcon: <ArrowDownZA />,
                type: "string",
              },
            ]}
            sortOption={sortOption}
            sortOrder={sortOrder}
            setSortOption={(value) => {
              setSortOption(value as "title" | "dateLastUpdate");
              setSortOrder(value === "title" ? "asc" : "desc");
            }}
            setSortOrder={(order) => setSortOrder(order as "asc" | "desc")}
          />
          <div className="mb-4 flex items-center">
            <SelectItemsPerPage
              setCurrentPage={setCurrentPage}
              itemsPerPage={itemsPerPage}
              setItemsPerPage={setItemsPerPage}
            />
          </div>

          <Separator className="my-2 w-full" />
          <Separator className="my-1 w-full" />

          {/* Filters */}
          <div className="flex items-center justify-center">
            <Label className="text-lg font-semibold">Filters</Label>
          </div>
          <Separator className="my-2 w-full" />

          <div className="flex flex-col">
            {/* Library, one at a time */}
            <Label className="text-md font-semibold mb-1">Library</Label>
            <div className="ml-2 flex flex-wrap gap-2">
              {libraries.map((section) => (
                <Badge
                  key={section.title}
                  className="cursor-pointer text-sm active:scale-95 hover:brightness-120"
                  variant={library === section.title ? "default" : "outline"}
                  onClick={() => selectLibrary(section.title)}
                >
                  {section.title} ({section.sets})
                </Badge>
              ))}
            </div>
            <Separator className="my-4 w-full" />

            {/* In-Database Filter */}
            <Label className="text-md font-semibold mb-1">In-Database Filter</Label>
            <div className="ml-2 flex flex-wrap gap-2">
              {CREATOR_PAGE_FILTER_IN_DB_OPTIONS.map((option) => (
                <Badge
                  key={option.value}
                  className={cn(
                    "cursor-pointer text-sm active:scale-95 hover:brightness-120",
                    filterInDB === option.value && option.value === "inDB" && "bg-green-500 text-primary-foreground",
                    filterInDB === option.value && option.value === "notInDB" && "bg-red-500 text-primary-foreground",
                    filterInDB === option.value &&
                      option.value === "otherSetInDB" &&
                      "bg-yellow-500 text-primary-foreground",
                    filterInDB === option.value &&
                      (option.value === "upgradeAvailable" ||
                        option.value === "missingTypes" ||
                        option.value === "updatedSinceDownload") &&
                      "bg-orange-500 text-primary-foreground"
                  )}
                  variant={filterInDB === option.value ? "default" : "outline"}
                  onClick={() => {
                    setFilterInDB(filterInDB === option.value ? "" : option.value);
                    setCurrentPage(1);
                  }}
                >
                  {option.label}
                </Badge>
              ))}
            </div>
          </div>
        </div>

        <Separator className="my-1 w-full" />
        <DialogFooter className="flex flex-row items-center justify-end gap-2 px-4 pt-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={handleResetToDefaults}
            className="text-muted-foreground hover:text-foreground cursor-pointer"
          >
            {resetDefaultsFeedback ? (
              <>
                <Check className="h-4 w-4 mr-1.5 text-green-400" />
                Reset
              </>
            ) : (
              <>
                <RotateCcw className="h-4 w-4 mr-1.5" />
                Reset to Defaults
              </>
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
