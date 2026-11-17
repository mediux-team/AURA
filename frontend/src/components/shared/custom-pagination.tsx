"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import { useReducedMotion } from "motion/react";

import { useEffect, useState } from "react";

import { cn } from "@/lib/cn";

interface CustomPaginationProps {
  currentPage: number;
  totalPages: number;
  setCurrentPage: (page: number) => void;
  scrollToTop?: boolean;
  filterItemsLength?: number; // How many items there are in all
  itemsPerPage: number;
}

// The pages shown around the current one, with "…" where pages are left out, like 1 … 5 6 7 8 9 … 188
const pageList = (current: number, total: number): (number | "…")[] => {
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1);
  const pages = new Set([1, total, current - 1, current, current + 1]);
  // Near either end, show a few more so the row keeps its length
  if (current <= 4) [2, 3, 4, 5].forEach((page) => pages.add(page));
  if (current >= total - 3) [total - 4, total - 3, total - 2, total - 1].forEach((page) => pages.add(page));
  const sorted = [...pages].filter((page) => page >= 1 && page <= total).sort((a, b) => a - b);
  const list: (number | "…")[] = [];
  sorted.forEach((page, i) => {
    if (i > 0 && page - sorted[i - 1] > 1) list.push("…");
    list.push(page);
  });
  return list;
};

const pageButtonClass = (active = false) =>
  cn(
    "inline-flex h-9 min-w-9 cursor-pointer items-center justify-center rounded-lg px-2 text-sm font-medium tabular-nums transition-colors",
    "outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:pointer-events-none disabled:opacity-35",
    active
      ? "bg-primary/15 text-primary ring-1 ring-inset ring-primary/40"
      : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"
  );

export function CustomPagination({
  currentPage,
  totalPages,
  setCurrentPage,
  scrollToTop = true,
  filterItemsLength,
  itemsPerPage,
}: CustomPaginationProps) {
  const reduceMotion = useReducedMotion();

  const goTo = (page: number) => {
    const next = Math.min(Math.max(page, 1), Math.max(totalPages, 1));
    if (next === currentPage) return;
    setCurrentPage(next);
    if (scrollToTop) window.scrollTo({ top: 0, behavior: reduceMotion ? "auto" : "smooth" });
  };

  // Like 1–20 of 3,743
  const format = (n: number) => n.toLocaleString();
  const start = (currentPage - 1) * itemsPerPage + 1;
  const end =
    filterItemsLength !== undefined
      ? Math.min(currentPage * itemsPerPage, filterItemsLength)
      : currentPage * itemsPerPage;
  const count =
    filterItemsLength === 0
      ? "No results"
      : filterItemsLength !== undefined
        ? `${format(start)}–${format(end)} of ${format(filterItemsLength)}`
        : `${format(start)}–${format(end)}`;

  return (
    // On phones the count goes above the buttons, with room below for the floating buttons at the end of the page
    <nav
      aria-label="Pages"
      className="mt-6 flex flex-col items-center justify-center gap-x-5 gap-y-2 text-sm text-muted-foreground max-sm:mb-14 sm:flex-row sm:flex-wrap"
    >
      <span className="tabular-nums">{count}</span>

      {totalPages > 1 && (
        <div className="flex items-center gap-1">
          <button
            type="button"
            className={pageButtonClass()}
            onClick={() => goTo(currentPage - 1)}
            disabled={currentPage <= 1}
            aria-label="Previous page"
          >
            <ChevronLeft className="h-4 w-4" />
          </button>

          {/* The pages around this one on bigger screens, with this one as a box to type a page in */}
          {pageList(currentPage, totalPages).map((page, i) =>
            page === "…" ? (
              <span key={`gap-${i}`} className="hidden w-6 text-center sm:inline" aria-hidden>
                …
              </span>
            ) : page === currentPage ? (
              <PageInput key="current" currentPage={currentPage} totalPages={totalPages} onGoTo={goTo} />
            ) : (
              <button
                key={page}
                type="button"
                className={cn(pageButtonClass(), "hidden sm:inline-flex")}
                onClick={() => goTo(page)}
                aria-label={`Page ${page}`}
              >
                {page}
              </button>
            )
          )}

          {/* On phones only this page and how many there are */}
          <span className="px-1 tabular-nums sm:hidden">of {format(totalPages)}</span>

          <button
            type="button"
            className={pageButtonClass()}
            onClick={() => goTo(currentPage + 1)}
            disabled={currentPage >= totalPages}
            aria-label="Next page"
          >
            <ChevronRight className="h-4 w-4" />
          </button>
        </div>
      )}
    </nav>
  );
}

// The current page, as a box to type another page in. It goes there on Enter or when the box is left.
function PageInput({
  currentPage,
  totalPages,
  onGoTo,
}: {
  currentPage: number;
  totalPages: number;
  onGoTo: (page: number) => void;
}) {
  const [text, setText] = useState(String(currentPage));
  useEffect(() => setText(String(currentPage)), [currentPage]);

  const commit = () => {
    const page = parseInt(text, 10);
    if (isNaN(page)) setText(String(currentPage));
    else {
      onGoTo(page);
      // A page past either end goes to that end, which may be this page
      setText(String(Math.min(Math.max(page, 1), totalPages)));
    }
  };

  return (
    <input
      type="text"
      inputMode="numeric"
      value={text}
      onChange={(e) => setText(e.target.value.replace(/\D/g, ""))}
      onBlur={commit}
      onFocus={(e) => e.target.select()}
      onKeyDown={(e) => {
        if (e.key === "Enter") {
          commit();
          e.currentTarget.blur();
        }
        if (e.key === "Escape") {
          setText(String(currentPage));
          e.currentTarget.blur();
        }
      }}
      aria-label={`Page ${currentPage} of ${totalPages}, type a page to go to it`}
      title="Type a page and press Enter"
      style={{ width: `${Math.max(String(totalPages).length, 2) + 2.5}ch` }}
      className="h-9 rounded-lg bg-primary/15 text-center text-base font-semibold text-primary tabular-nums ring-1 ring-inset ring-primary/40 outline-none focus:ring-2 focus:ring-primary sm:text-sm"
    />
  );
}
