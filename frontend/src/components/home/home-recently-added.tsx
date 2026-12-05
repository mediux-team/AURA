"use client";

import { formatTimeAgo } from "@/helper/format-date-last-updates";

import Link from "next/link";

import { HomeCarousel, HomeCarouselItem } from "@/components/home/home-carousel";
import { AssetImage } from "@/components/shared/asset-image";
import { MediuxLink } from "@/components/shared/mediux-link";
import type { CarouselApi } from "@/components/ui/carousel";

import { cn } from "@/lib/cn";
import { useMediaStore } from "@/lib/stores/global-store-media-store";

import type { HomeRecentItem } from "@/types/home";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

// A small label under the poster
function Badge({ className, children }: { className: string; children: React.ReactNode }) {
  return (
    <span
      className={cn("inline-flex h-5 shrink-0 items-center rounded-full px-1.5 text-[11px] font-semibold", className)}
    >
      {children}
    </span>
  );
}

// One item added lately, opening its page
function RecentItemCard({ recent }: { recent: HomeRecentItem }) {
  const item = recent.item;
  const setMediaItem = useMediaStore((state) => state.setMediaItem);

  return (
    <Link
      href="/media-item/"
      onClick={() => setMediaItem(item as MediaItem)}
      title={item.title}
      className="group flex w-full flex-col gap-2 rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[var(--primary-dynamic)]"
    >
      {/* Poster */}
      <div className="relative overflow-hidden rounded-xl bg-secondary/40 shadow-md shadow-black/30 ring-1 ring-white/5 transition duration-300 group-hover:-translate-y-1 group-hover:ring-[var(--primary-dynamic)]/60">
        <AssetImage image={item as MediaItem} imageType="item" className="w-full" frame={false} />
      </div>

      {/* Title, a new episode and when */}
      <div className="flex min-w-0 flex-col gap-1 px-0.5">
        <span className="truncate text-[13px] font-semibold leading-snug transition-colors group-hover:text-[var(--primary-dynamic)] sm:text-sm">
          {item.title}
        </span>
        {recent.new_episode && (
          <span className="flex">
            <Badge className="bg-violet-500/15 text-violet-400">New episode</Badge>
          </span>
        )}
        <span className="text-xs text-muted-foreground">Added {formatTimeAgo(recent.added_at * 1000)}</span>
      </div>
    </Link>
  );
}

// The movies and shows added to the media server lately that have sets but none saved, in a carousel
export function HomeRecentlyAdded({
  recentlyAdded,
  setApi,
}: {
  recentlyAdded: HomeRecentItem[];
  setApi: (api: CarouselApi) => void;
}) {
  if (recentlyAdded.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        No items added lately have sets on <MediuxLink /> that you haven&apos;t saved.
      </p>
    );
  }
  return (
    <HomeCarousel setApi={setApi}>
      {recentlyAdded.map((recent) => (
        <HomeCarouselItem key={`${recent.item.library_title}|${recent.item.rating_key}`}>
          <RecentItemCard recent={recent} />
        </HomeCarouselItem>
      ))}
    </HomeCarousel>
  );
}
