import { ChevronDown, User } from "lucide-react";

import React, { useState } from "react";
import { Link } from "react-router";

import { FavoriteRankBadge } from "@/components/shared/favorite-rank-badge";
import { PopoverHelp } from "@/components/shared/popover-help";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";

import { cn } from "@/lib/cn";

import type { SelectedTypes } from "@/types/media-and-posters/media-item-and-library";

// The card for an item on the Saved Items, Download Queue and Failed pages.
// Nothing covers the poster. Laid out like the Media Items page cards, and a list on a phone.

export interface ItemCardChip {
  key: string;
  label: React.ReactNode;
  tone?: "green" | "red" | "amber" | "muted";
  title?: string; // Explains the chip on hover
}

export interface ItemCardIcon {
  key: string;
  icon: React.ComponentType<{ className?: string }>;
  label: string; // What it means, shown on hover
  tone?: "green" | "amber" | "muted";
}

export interface ItemCardSet {
  key: string;
  creator: string;
  setID: string;
  href?: string; // The set ID isn't a link when it isn't set
  title?: string; // The set's name, shown on hover
}

interface ItemCardProps {
  poster: React.ReactNode;
  title: string;
  titleHref?: string; // No link when it isn't set
  onTitleClick?: () => void;
  details: string[]; // Year, library and edition
  menu?: React.ReactNode;
  chips?: ItemCardChip[]; // On the details line, on the right
  icons?: ItemCardIcon[]; // On the details line, on the right, each explained on hover
  sets?: ItemCardSet[];
  info?: React.ReactNode[]; // One muted line each
  types?: string[]; // The image types, under the info. Empty says no types are selected.
  more?: { label: string; content: React.ReactNode }; // A link that shows more under the card
  onSelect?: () => void; // Set in Bulk Edit, a click anywhere on the card selects it instead of following links
  selected?: boolean;
  overlay?: React.ReactNode; // Shown over the card while something is busy
  children?: React.ReactNode; // The card's dialogs
}

const chipTones: Record<NonNullable<ItemCardChip["tone"]>, string> = {
  green: "bg-green-500/15 text-green-400",
  red: "bg-red-500/15 text-red-400",
  amber: "bg-amber-400/15 text-amber-300",
  muted: "bg-secondary text-foreground/80",
};

// selectedTypesList is the image types the sets download, like Poster, Backdrop, Titlecards
export const selectedTypesList = (types: SelectedTypes[], extra: string[] = []) => {
  const has = (key: keyof SelectedTypes) => types.some((selected) => selected?.[key]);
  return [
    has("poster") && "Poster",
    has("backdrop") && "Backdrop",
    has("season_poster") && "Season Posters",
    has("special_season_poster") && "Special Season Poster",
    has("titlecard") && "Titlecards",
    ...extra,
  ].filter(Boolean) as string[];
};

// ImageTypeLines shows the image types with the poster and backdrop on one line, the season posters and titlecards on the next
export function ImageTypeLines({ types, className }: { types: string[]; className?: string }) {
  if (types.length === 0) return <p className={cn("text-red-400", className)}>No selected types</p>;
  const itemTypes = ["Poster", "Backdrop"];
  const seasonTypes = ["Season Posters", "Special Season Poster", "Titlecards"];
  const lines = [
    types.filter((type) => itemTypes.includes(type)),
    types.filter((type) => seasonTypes.includes(type)),
    types.filter((type) => !itemTypes.includes(type) && !seasonTypes.includes(type)),
  ].filter((line) => line.length > 0);
  return (
    <div className={className}>
      {lines.map((line) => (
        <p key={line.join()}>{line.join(" • ")}</p>
      ))}
    </div>
  );
}

// ItemCardChips are small status chips
export function ItemCardChips({ chips, className }: { chips: ItemCardChip[]; className?: string }) {
  if (chips.length === 0) return null;
  return (
    <div className={cn("flex flex-wrap gap-1.5", className)}>
      {chips.map((chip) => (
        <span
          key={chip.key}
          title={chip.title}
          className={cn(
            "inline-flex h-[22px] items-center gap-1 rounded-full px-2 text-xs font-medium whitespace-nowrap",
            chipTones[chip.tone ?? "muted"]
          )}
        >
          {chip.label}
        </span>
      ))}
    </div>
  );
}

const iconTones: Record<NonNullable<ItemCardIcon["tone"]>, string> = {
  green: "text-green-400",
  amber: "text-amber-300",
  muted: "text-muted-foreground/70",
};

// ItemCardIcons are small status icons, each explained in a tooltip and on click
export function ItemCardIcons({ icons, className }: { icons: ItemCardIcon[]; className?: string }) {
  if (icons.length === 0) return null;
  return (
    <div className={cn("flex items-center gap-2", className)}>
      {icons.map(({ key, icon: Icon, label, tone }) => (
        <PopoverHelp
          key={key}
          ariaLabel={label}
          side="top"
          className="w-60 text-sm leading-snug"
          trigger={
            <button
              type="button"
              title={label}
              aria-label={label}
              className="inline-flex cursor-help rounded outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <Icon className={cn("h-4 w-4", iconTones[tone ?? "muted"])} />
            </button>
          }
        >
          {label}
        </PopoverHelp>
      ))}
    </div>
  );
}

// ItemCardSetLine is a set's creator and ID
export function ItemCardSetLine({ set }: { set: ItemCardSet }) {
  return (
    <div className="flex min-w-0 items-center gap-1.5 text-[13px] text-muted-foreground">
      <Avatar className="h-[18px] w-[18px] shrink-0 rounded-full">
        <AvatarImage src={`/api/images/mediux/avatar?username=${set.creator}`} />
        <AvatarFallback>
          <User className="h-3 w-3" />
        </AvatarFallback>
      </Avatar>
      {set.creator && (
        <Link to={`/creator/${set.creator}`} className="truncate text-foreground/90 hover:underline">
          {set.creator}
        </Link>
      )}
      <FavoriteRankBadge username={set.creator} />
      {set.creator && <span aria-hidden="true">·</span>}
      {set.href ? (
        <Link to={set.href} title={set.title} className="shrink-0 text-[var(--primary-dynamic)] hover:underline">
          {set.setID}
        </Link>
      ) : (
        <span title={set.title} className="shrink-0 text-[var(--primary-dynamic)]">
          {set.setID}
        </span>
      )}
    </div>
  );
}

// The grid of item cards, the Media Items page grid and a list on a phone
export const ITEM_CARD_GRID = "gap-x-3 gap-y-5 sm:gap-x-4 sm:gap-y-6 max-sm:grid-cols-1 max-sm:gap-0";

export function ItemCard({
  poster,
  title,
  titleHref,
  onTitleClick,
  details,
  menu,
  chips = [],
  icons = [],
  sets = [],
  info = [],
  types,
  more,
  onSelect,
  selected = false,
  overlay,
  children,
}: ItemCardProps) {
  const [isMoreOpen, setIsMoreOpen] = useState(false);

  const titleText = titleHref ? (
    <Link
      to={titleHref}
      onClick={onTitleClick}
      className="line-clamp-2 min-w-0 flex-1 text-[15px] font-semibold leading-tight hover:text-[var(--primary-dynamic)] sm:text-sm sm:leading-snug"
    >
      {title}
    </Link>
  ) : (
    <span className="line-clamp-2 min-w-0 flex-1 text-[15px] font-semibold leading-tight sm:text-sm sm:leading-snug">
      {title}
    </span>
  );

  // In Bulk Edit a click selects the card, except in its menu and dialogs
  const selectOnClick = (e: React.MouseEvent) => {
    if (!onSelect) return;
    const target = e.target as HTMLElement;
    if (target.closest("[data-card-menu]") || !e.currentTarget.contains(target)) return;
    e.preventDefault();
    e.stopPropagation();
    onSelect();
  };

  return (
    <article
      className={cn(
        "relative flex min-w-0 gap-3.5 rounded-xl border-b border-border px-1 py-3.5 transition-colors sm:-m-1.5 sm:flex-col sm:gap-2 sm:border-0 sm:p-1.5",
        onSelect && "cursor-pointer select-none hover:bg-secondary/40",
        selected && "bg-[var(--primary-dynamic)]/10 ring-2 ring-[var(--primary-dynamic)] max-sm:border-transparent"
      )}
      onClickCapture={selectOnClick}
      {...(onSelect
        ? {
            role: "checkbox",
            "aria-checked": selected,
            "aria-label": `Select '${title}'`,
            tabIndex: 0,
            onKeyDown: (e: React.KeyboardEvent) => {
              if (e.target === e.currentTarget && (e.key === " " || e.key === "Enter")) {
                e.preventDefault();
                onSelect();
              }
            },
          }
        : {})}
    >
      {overlay && (
        <div className="absolute inset-0 z-10 flex items-center justify-center rounded-xl bg-black/60 text-sm">
          {overlay}
        </div>
      )}

      {/* Poster */}
      <div className="w-[112px] shrink-0 self-start overflow-hidden rounded-xl bg-secondary/40 shadow-md shadow-black/30 ring-1 ring-white/5 sm:w-full">
        {poster}
      </div>

      <div className="flex min-w-0 flex-1 flex-col gap-1.5 sm:px-0.5">
        {/* Title, then the details with the chips on the right */}
        <div className="flex flex-col">
          <div className="flex items-start gap-2">
            {titleText}
            {menu && (
              <div data-card-menu className="-mt-1.5 -mr-1.5 shrink-0">
                {menu}
              </div>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
            {details.length > 0 && (
              <p className="text-[13px] leading-tight text-muted-foreground sm:text-xs">{details.join(" · ")}</p>
            )}
            <div className="ml-auto flex items-center gap-2">
              <ItemCardIcons icons={icons} />
              <ItemCardChips chips={chips} />
            </div>
          </div>
        </div>

        {sets.map((set) => (
          <ItemCardSetLine key={set.key} set={set} />
        ))}

        {info.map((line, index) => (
          <p key={index} className="text-xs leading-relaxed text-muted-foreground">
            {line}
          </p>
        ))}

        {types && <ImageTypeLines types={types} className="text-xs leading-relaxed text-muted-foreground" />}

        {more && (
          <>
            <button
              type="button"
              aria-expanded={isMoreOpen}
              className="inline-flex w-fit items-center gap-1 py-1 text-[13px] font-medium text-foreground/85 hover:text-foreground cursor-pointer"
              onClick={() => setIsMoreOpen((open) => !open)}
            >
              {isMoreOpen ? "Hide" : more.label}
              <ChevronDown className={cn("h-3.5 w-3.5 transition-transform", isMoreOpen && "rotate-180")} />
            </button>
            {isMoreOpen && <div className="text-xs">{more.content}</div>}
          </>
        )}
      </div>

      {children}
    </article>
  );
}
