"use client";

import { useEffect, useRef, useState } from "react";

import { HOME_CARD_GRID_GAP } from "@/components/shared/media-item-card";
import { ResponsiveGrid } from "@/components/shared/responsive-grid";
import { Skeleton } from "@/components/ui/skeleton";

// Single skeleton card, shaped like a Media Items page card
export const HomeMediaItemCardSkeleton: React.FC = () => (
  <div className="flex flex-col gap-2">
    <Skeleton className="aspect-[2/3] w-full rounded-xl" />
    <Skeleton className="h-4 w-4/5" />
    <Skeleton className="h-3 w-1/2" />
  </div>
);

// Grid of skeleton cards, laid out like the Media Items page's cards.
// Phones show two rows, wider screens one row of as many cards as fit.
export const HomeMediaItemCardSkeletonGrid: React.FC = () => {
  const wrapperRef = useRef<HTMLDivElement>(null);
  const [columns, setColumns] = useState(2);

  // The grid's columns change with the screen size and view density, so they're measured
  useEffect(() => {
    const grid = wrapperRef.current?.querySelector<HTMLElement>(".grid");
    if (!grid) return;
    const measure = () => {
      const count = getComputedStyle(grid).gridTemplateColumns.split(" ").filter(Boolean).length;
      setColumns(Math.max(1, count));
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(grid);
    return () => observer.disconnect();
  }, []);

  const cards = columns <= 2 ? columns * 2 : columns;
  return (
    <div ref={wrapperRef}>
      <ResponsiveGrid size="regular" className={HOME_CARD_GRID_GAP}>
        {Array.from({ length: cards }).map((_, i) => (
          <HomeMediaItemCardSkeleton key={i} />
        ))}
      </ResponsiveGrid>
    </div>
  );
};
