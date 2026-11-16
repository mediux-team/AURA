"use client";

import * as DialogPrimitive from "@radix-ui/react-dialog";
import { Check, RotateCcw, Search, SlidersHorizontal, X } from "lucide-react";

import React, { useEffect, useMemo, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";

import { cn } from "@/lib/cn";

import { ITEMS_PER_PAGE_OPTIONS } from "@/types/ui-options";

// A filter that's on, shown as a chip that turns it off
export type ActiveFilter = { key: string; label: string; onRemove: () => void };

// The chips of the filters that are on, with Clear all
function ActiveFilterChips({
  filters,
  onClearAll,
  className,
}: {
  filters: ActiveFilter[];
  onClearAll: () => void;
  className?: string;
}) {
  if (filters.length === 0) return null;
  return (
    <div className={cn("flex flex-wrap items-center gap-1.5", className)}>
      {filters.map((filter) => (
        <span
          key={filter.key}
          className="inline-flex h-7 max-w-full items-center gap-1 rounded-full bg-primary/15 pl-3 pr-1 text-xs font-medium text-primary ring-1 ring-inset ring-primary/30"
        >
          <span className="truncate">{filter.label}</span>
          <button
            type="button"
            onClick={filter.onRemove}
            aria-label={`Remove ${filter.label}`}
            className="inline-flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center rounded-full hover:bg-primary/20"
          >
            <X className="h-3 w-3" />
          </button>
        </span>
      ))}
      {filters.length > 1 && (
        <button
          type="button"
          onClick={onClearAll}
          className="h-7 cursor-pointer rounded-full px-2 text-xs font-medium text-muted-foreground hover:text-foreground"
        >
          Clear all
        </button>
      )}
    </div>
  );
}

// The Filters button, with how many filters are on
const FilterTrigger = React.forwardRef<
  HTMLButtonElement,
  React.ComponentProps<"button"> & { label: string; count: number }
>(function FilterTrigger({ label, count, className, ...props }, ref) {
  return (
    <Button ref={ref} variant="outline" className={cn("h-9 min-w-0 cursor-pointer gap-2", className)} {...props}>
      <SlidersHorizontal className="h-4 w-4 shrink-0" />
      <span className="truncate">{label}</span>
      {count > 0 && (
        <span className="inline-flex h-5 min-w-5 shrink-0 items-center justify-center rounded-full bg-[var(--primary-dynamic)] px-1.5 text-xs font-bold text-primary-foreground">
          {count}
        </span>
      )}
    </Button>
  );
});

type FilterPanelProps = {
  title?: string;
  description?: string;
  triggerLabel?: string;
  triggerClassName?: string;
  className?: string;
  // The filters that are on, for the count and the chips at the top of the panel
  activeFilters: ActiveFilter[];
  onClearAll: () => void;
  // Back to the defaults, left out when there's nothing to reset
  onReset?: () => void;
  resetLabel?: string;
  children: React.ReactNode;
};

// The Filters button and the side panel it opens, from the right or from the bottom on a phone.
// Changes apply straight away, so the panel only has Done.
export function FilterPanel({
  title = "Filters",
  description,
  triggerLabel = "Filters",
  triggerClassName,
  className,
  activeFilters,
  onClearAll,
  onReset,
  resetLabel = "Reset",
  children,
}: FilterPanelProps) {
  const [open, setOpen] = useState(false);
  const contentRef = useRef<HTMLDivElement>(null);
  const [resetDone, setResetDone] = useState(false);

  useEffect(() => {
    if (!resetDone) return;
    const timer = setTimeout(() => setResetDone(false), 1500);
    return () => clearTimeout(timer);
  }, [resetDone]);

  return (
    <div className={cn("flex min-w-0 items-center", className)}>
      <DialogPrimitive.Root open={open} onOpenChange={setOpen}>
        <DialogPrimitive.Trigger asChild>
          <FilterTrigger label={triggerLabel} count={activeFilters.length} className={triggerClassName} />
        </DialogPrimitive.Trigger>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Overlay className="fixed inset-0 z-[150] bg-black/50 backdrop-blur-[2px] data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=closed]:animate-out data-[state=closed]:fade-out-0" />
          <DialogPrimitive.Content
            ref={contentRef}
            // Focus the panel, not its close button, so the button doesn't show a focus ring
            onOpenAutoFocus={(e) => {
              e.preventDefault();
              contentRef.current?.focus();
            }}
            tabIndex={-1}
            className={cn(
              // Above the floating buttons
              "fixed z-[150] flex flex-col bg-background shadow-2xl outline-none duration-200",
              "data-[state=open]:animate-in data-[state=closed]:animate-out",
              // A sheet from the bottom on a phone
              "inset-x-0 bottom-0 max-h-[88dvh] rounded-t-2xl border-t",
              "max-sm:data-[state=open]:slide-in-from-bottom max-sm:data-[state=closed]:slide-out-to-bottom",
              // A panel from the right on bigger screens
              "sm:inset-y-0 sm:right-0 sm:left-auto sm:max-h-none sm:w-[420px] sm:rounded-none sm:rounded-l-2xl sm:border-t-0 sm:border-l",
              "sm:data-[state=open]:slide-in-from-right sm:data-[state=closed]:slide-out-to-right"
            )}
          >
            <div className="mx-auto mt-2 h-1 w-10 shrink-0 rounded-full bg-muted sm:hidden" aria-hidden />
            <div className="flex shrink-0 items-start justify-between gap-3 px-5 pt-4 pb-3 sm:pt-5">
              <div className="min-w-0">
                <DialogPrimitive.Title className="text-base font-semibold">{title}</DialogPrimitive.Title>
                {description ? (
                  <DialogPrimitive.Description className="mt-0.5 text-xs text-muted-foreground">
                    {description}
                  </DialogPrimitive.Description>
                ) : (
                  <DialogPrimitive.Description className="sr-only">
                    Changes apply straight away
                  </DialogPrimitive.Description>
                )}
              </div>
              <DialogPrimitive.Close asChild>
                <Button variant="ghost" size="icon" className="-mt-1 -mr-2 h-8 w-8 cursor-pointer" aria-label="Close">
                  <X className="h-4 w-4" />
                </Button>
              </DialogPrimitive.Close>
            </div>

            {activeFilters.length > 0 && (
              <ActiveFilterChips filters={activeFilters} onClearAll={onClearAll} className="shrink-0 px-5 pb-3" />
            )}

            <div className="min-h-0 flex-1 divide-y divide-border/60 overflow-y-auto border-t border-border/60 px-5">
              {children}
            </div>

            <div className="flex shrink-0 items-center justify-between gap-2 border-t border-border/60 px-5 py-3">
              {onReset ? (
                <Button
                  variant="ghost"
                  size="sm"
                  className="cursor-pointer text-muted-foreground hover:text-foreground"
                  onClick={() => {
                    onReset();
                    setResetDone(true);
                  }}
                >
                  {resetDone ? <Check className="h-4 w-4 text-green-400" /> : <RotateCcw className="h-4 w-4" />}
                  {resetDone ? "Done" : resetLabel}
                </Button>
              ) : (
                <span />
              )}
              <DialogPrimitive.Close asChild>
                <Button size="sm" className="cursor-pointer px-5">
                  Done
                </Button>
              </DialogPrimitive.Close>
            </div>
          </DialogPrimitive.Content>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
    </div>
  );
}

// A titled group of options in the panel
export function FilterSection({
  title,
  hint,
  action,
  children,
}: {
  title: string;
  hint?: React.ReactNode;
  action?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <section className="py-4">
      <div className="mb-2.5 flex min-h-5 items-center justify-between gap-2">
        <h3 className="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">{title}</h3>
        {action}
      </div>
      {children}
      {hint && <p className="mt-2 text-xs text-muted-foreground">{hint}</p>}
    </section>
  );
}

// A small text button for a section, like Clear
export function SectionAction({ onClick, children }: { onClick: () => void; children: React.ReactNode }) {
  return (
    <button type="button" onClick={onClick} className="cursor-pointer text-xs font-medium text-primary hover:underline">
      {children}
    </button>
  );
}

export type FilterOption<T extends string> = { value: T; label: string; count?: number };

const chipClass = (active: boolean) =>
  cn(
    "inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full px-3 text-xs font-medium ring-1 ring-inset transition-colors active:scale-95",
    active
      ? "bg-primary/15 text-primary ring-primary/40"
      : "text-muted-foreground ring-border hover:bg-muted/60 hover:text-foreground"
  );

function ChipCount({ count }: { count?: number }) {
  if (count === undefined) return null;
  return <span className="tabular-nums opacity-70">{count}</span>;
}

// Chips where one can be picked. With anyLabel, the first chip turns the filter off.
export function ChoiceChips<T extends string>({
  options,
  value,
  onChange,
  anyLabel,
  anyValue = "" as T,
}: {
  options: FilterOption<T>[];
  value: T;
  onChange: (value: T) => void;
  anyLabel?: string;
  anyValue?: T;
}) {
  const all = anyLabel ? [{ value: anyValue, label: anyLabel } as FilterOption<T>, ...options] : options;
  return (
    <div role="radiogroup" className="flex flex-wrap gap-1.5">
      {all.map((option) => {
        const active = value === option.value;
        return (
          <button
            key={option.value || "__any__"}
            type="button"
            role="radio"
            aria-checked={active}
            onClick={() => onChange(option.value)}
            className={chipClass(active)}
          >
            {option.label}
            <ChipCount count={option.count} />
          </button>
        );
      })}
    </div>
  );
}

// Chips where any number can be picked. None picked means all.
export function ToggleChips<T extends string>({
  options,
  values,
  onChange,
  minSelected = 0,
}: {
  options: FilterOption<T>[];
  values: T[];
  onChange: (values: T[]) => void;
  minSelected?: number;
}) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {options.map((option) => {
        const active = values.includes(option.value);
        const locked = active && values.length <= minSelected;
        return (
          <button
            key={option.value}
            type="button"
            aria-pressed={active}
            disabled={locked}
            title={locked ? "At least one has to stay on" : undefined}
            onClick={() => onChange(active ? values.filter((v) => v !== option.value) : [...values, option.value])}
            className={cn(chipClass(active), locked && "cursor-not-allowed opacity-70 active:scale-100")}
          >
            {active && <Check className="h-3.5 w-3.5" />}
            {option.label}
            <ChipCount count={option.count} />
          </button>
        );
      })}
    </div>
  );
}

// Buttons side by side where one is picked, for a few short options
export function SegmentedControl<T extends string | number>({
  options,
  value,
  onChange,
  className,
  ariaLabel,
}: {
  options: { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
  className?: string;
  ariaLabel?: string;
}) {
  return (
    <div
      role="radiogroup"
      aria-label={ariaLabel}
      className={cn("flex rounded-lg bg-muted/40 p-1 ring-1 ring-inset ring-border/60", className)}
    >
      {options.map((option) => {
        const active = value === option.value;
        return (
          <button
            key={String(option.value)}
            type="button"
            role="radio"
            aria-checked={active}
            onClick={() => onChange(option.value)}
            className={cn(
              "h-7 min-w-0 flex-1 cursor-pointer truncate rounded-md px-2.5 text-xs font-medium whitespace-nowrap transition-colors",
              active
                ? "bg-primary/15 text-primary ring-1 ring-inset ring-primary/40"
                : "text-muted-foreground hover:text-foreground"
            )}
          >
            {option.label}
          </button>
        );
      })}
    </div>
  );
}

export type SortFieldOption = { value: string; label: string; type: "string" | "number" | "date" };

const directionLabels = {
  date: { desc: "Newest", asc: "Oldest" },
  string: { asc: "A–Z", desc: "Z–A" },
  number: { desc: "High–Low", asc: "Low–High" },
} as const;

// What to sort by and which way. Picking a new sort starts it the usual way: A-Z for text, newest or highest first.
export function SortField({
  options,
  sortOption,
  sortOrder,
  onSortOptionChange,
  onSortOrderChange,
}: {
  options: SortFieldOption[];
  sortOption: string;
  sortOrder: "asc" | "desc";
  onSortOptionChange: (value: string) => void;
  onSortOrderChange: (order: "asc" | "desc") => void;
}) {
  const selected = options.find((option) => option.value === sortOption);
  const labels = directionLabels[selected?.type ?? "string"];
  const directions: { value: "asc" | "desc"; label: string }[] =
    selected?.type === "string"
      ? [
          { value: "asc", label: labels.asc },
          { value: "desc", label: labels.desc },
        ]
      : [
          { value: "desc", label: labels.desc },
          { value: "asc", label: labels.asc },
        ];

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Select
        value={sortOption}
        onValueChange={(value) => {
          onSortOptionChange(value);
          const next = options.find((option) => option.value === value);
          onSortOrderChange(next?.type === "string" ? "asc" : "desc");
        }}
      >
        <SelectTrigger aria-label="Sort by" className="h-9 min-w-40 flex-1 cursor-pointer">
          <SelectValue placeholder="Sort by" />
        </SelectTrigger>
        {/* Above the panel */}
        <SelectContent className="z-[160]">
          {options.map((option) => (
            <SelectItem key={option.value} value={option.value} className="cursor-pointer">
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {selected && (
        <SegmentedControl
          ariaLabel="Sort direction"
          options={directions}
          value={sortOrder}
          onChange={onSortOrderChange}
          className="w-44 shrink-0"
        />
      )}
    </div>
  );
}

// How many per page, from the usual numbers or any other
export function PerPageField({ value, onChange }: { value: number; onChange: (value: number) => void }) {
  const isPreset = ITEMS_PER_PAGE_OPTIONS.includes(value);
  const [custom, setCustom] = useState(isPreset ? "" : String(value));

  useEffect(() => {
    if (ITEMS_PER_PAGE_OPTIONS.includes(value)) setCustom("");
  }, [value]);

  const applyCustom = () => {
    const parsed = parseInt(custom, 10);
    if (!isNaN(parsed) && parsed >= 1 && parsed <= 9999 && parsed !== value) onChange(parsed);
  };

  return (
    <div className="flex items-center gap-2">
      <SegmentedControl
        ariaLabel="Items per page"
        options={ITEMS_PER_PAGE_OPTIONS.map((n) => ({ value: n, label: String(n) }))}
        value={isPreset ? value : -1}
        onChange={onChange}
        className="flex-1"
      />
      <Input
        type="number"
        inputMode="numeric"
        min={1}
        max={9999}
        placeholder="Other"
        aria-label="Other number per page"
        value={custom}
        onChange={(e) => setCustom(e.target.value)}
        onBlur={applyCustom}
        onKeyDown={(e) => {
          if (e.key === "Enter") applyCustom();
        }}
        className={cn(
          "h-9 w-[4.5rem] shrink-0 text-center text-xs [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none",
          !isPreset && "ring-1 ring-primary/40"
        )}
      />
    </div>
  );
}

// A setting that's on or off, with what it does under it. The whole row toggles it.
export function SwitchRow({
  label,
  description,
  checked,
  onCheckedChange,
  disabled,
}: {
  label: string;
  description?: React.ReactNode;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
}) {
  const id = React.useId();
  return (
    <div className="flex items-start justify-between gap-4 py-2 first:pt-0 last:pb-0">
      <label htmlFor={id} className={cn("min-w-0 cursor-pointer", disabled && "cursor-not-allowed opacity-60")}>
        <span className="block text-sm font-medium">{label}</span>
        {description && <span className="mt-0.5 block text-xs text-muted-foreground">{description}</span>}
      </label>
      <Switch
        id={id}
        checked={checked}
        onCheckedChange={onCheckedChange}
        disabled={disabled}
        className="mt-0.5 cursor-pointer"
      />
    </div>
  );
}

export type CheckListOption = { value: string; label: string; group?: string };

// A list to tick any number of, with a search when it's long. None ticked means all.
export function CheckList({
  options,
  selected,
  onChange,
  searchPlaceholder = "Search",
  sortSelectedFirst = false,
}: {
  options: CheckListOption[];
  selected: string[];
  onChange: (selected: string[]) => void;
  searchPlaceholder?: string;
  sortSelectedFirst?: boolean;
}) {
  const [query, setQuery] = useState("");
  const showSearch = options.length > 8;

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    const matches = q ? options.filter((option) => option.label.toLowerCase().includes(q)) : options;
    if (!sortSelectedFirst) return matches;
    return [...matches].sort((a, b) => Number(selected.includes(b.value)) - Number(selected.includes(a.value)));
  }, [options, query, selected, sortSelectedFirst]);

  return (
    <div className="overflow-hidden rounded-lg ring-1 ring-inset ring-border/70">
      {showSearch && (
        <div className="relative border-b border-border/60">
          <Search className="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={searchPlaceholder}
            className="h-9 w-full bg-transparent pr-3 pl-8 text-sm outline-none placeholder:text-muted-foreground"
          />
        </div>
      )}
      <div className="max-h-64 overflow-y-auto p-1">
        {shown.length === 0 && <p className="px-3 py-4 text-center text-xs text-muted-foreground">No matches</p>}
        {shown.map((option, index) => {
          const checked = selected.includes(option.value);
          const newGroup = option.group && option.group !== shown[index - 1]?.group;
          return (
            <React.Fragment key={option.value}>
              {newGroup && (
                <p className="px-2.5 pt-2.5 pb-1 text-[10px] font-semibold tracking-wide text-muted-foreground uppercase">
                  {option.group}
                </p>
              )}
              <button
                type="button"
                role="checkbox"
                aria-checked={checked}
                onClick={() =>
                  onChange(checked ? selected.filter((v) => v !== option.value) : [...selected, option.value])
                }
                className={cn(
                  "flex w-full cursor-pointer items-center gap-2.5 rounded-md px-2.5 py-1.5 text-left text-sm transition-colors",
                  checked
                    ? "bg-primary/10 text-foreground"
                    : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"
                )}
              >
                <span
                  className={cn(
                    "flex h-4 w-4 shrink-0 items-center justify-center rounded-[4px] ring-1 ring-inset",
                    checked ? "bg-primary text-primary-foreground ring-primary" : "ring-border"
                  )}
                >
                  {checked && <Check className="h-3 w-3" strokeWidth={3} />}
                </span>
                <span className="truncate">{option.label}</span>
              </button>
            </React.Fragment>
          );
        })}
      </div>
    </div>
  );
}
