"use client";

import { formatTimeAgo } from "@/helper/format-date-last-updates";
import { Star } from "lucide-react";

import Link from "next/link";

import { HomeCarousel, HomeCarouselItem } from "@/components/home/home-carousel";
import { AssetImage } from "@/components/shared/asset-image";
import { MediuxLink } from "@/components/shared/mediux-link";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import type { CarouselApi } from "@/components/ui/carousel";

import { cn } from "@/lib/cn";
import { useMediaStore } from "@/lib/stores/global-store-media-store";

import type { HomeNewSet, HomeNewSets as HomeNewSetsData } from "@/types/home";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

// The set's own image in a poster frame, else the item's poster
function NewSetImage({ set }: { set: HomeNewSet }) {
  const image = set.image;
  if (!image) {
    return <AssetImage image={set.item as MediaItem} imageType="item" className="w-full" frame={false} />;
  }
  if (image.type === "poster" || image.type === "season_poster" || image.type === "collection_poster") {
    return <AssetImage image={image} imageType="mediux" className="w-full" frame={false} />;
  }
  // A backdrop or titlecard sits in the middle of the frame
  return (
    <div className="flex aspect-[2/3] w-full items-center">
      <AssetImage
        image={image}
        imageType="mediux"
        aspect={image.type === "titlecard" ? "titlecard" : "backdrop"}
        className="w-full"
        frame={false}
      />
    </div>
  );
}

// One new set, opening its item's page at the set
function NewSetCard({ set }: { set: HomeNewSet }) {
  const item = set.item;
  const setMediaItem = useMediaStore((state) => state.setMediaItem);

  return (
    <div className="flex w-full flex-col gap-1">
      <Link
        href={`/media-item/#set-${encodeURIComponent(set.set_id)}`}
        onClick={() => setMediaItem(item as MediaItem)}
        title={set.set_title}
        className="group flex w-full flex-col gap-2 rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[var(--primary-dynamic)]"
      >
        {/* The set's image */}
        <div className="relative overflow-hidden rounded-xl bg-secondary/40 shadow-md shadow-black/30 ring-1 ring-white/5 transition duration-300 group-hover:-translate-y-1 group-hover:ring-[var(--primary-dynamic)]/60">
          <NewSetImage set={set} />
          {set.set_type === "collection" && (
            <span className="absolute top-1.5 left-1.5 inline-flex h-5 items-center rounded-full bg-black/70 px-1.5 text-[11px] font-semibold text-violet-300 backdrop-blur-sm">
              Collection Set
            </span>
          )}
        </div>

        {/* Title, new or updated, and when */}
        <div className="flex min-w-0 flex-col gap-1 px-0.5">
          <span
            title={item.title}
            className="truncate text-[13px] font-semibold leading-snug transition-colors group-hover:text-[var(--primary-dynamic)] sm:text-sm"
          >
            {item.title}
          </span>
          <span className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
            <span
              className={cn(
                "inline-flex h-5 shrink-0 items-center rounded-full px-1.5 text-[11px] font-semibold",
                set.new ? "bg-green-500/15 text-green-400" : "bg-sky-500/15 text-sky-400"
              )}
            >
              {set.new ? "New" : "Updated"}
            </span>
            {set.favorite_rank > 0 && (
              <span title="Favorite creator" aria-label="Favorite creator" className="shrink-0 text-amber-400">
                <Star className="h-3.5 w-3.5 fill-current" />
              </span>
            )}
            <span className="truncate">{formatTimeAgo(set.updated_at)}</span>
          </span>
        </div>
      </Link>

      {/* The creator, opening their page */}
      <Link
        href={`/creator/${set.set_creator}`}
        className="flex min-w-0 items-center gap-1.5 self-start px-0.5 text-xs text-muted-foreground hover:text-foreground hover:underline"
      >
        <Avatar className="h-4 w-4 shrink-0">
          <AvatarImage src={`/api/images/mediux/avatar?username=${set.set_creator}`} />
          <AvatarFallback className="text-[8px]">{set.set_creator.slice(0, 1).toUpperCase()}</AvatarFallback>
        </Avatar>
        <span className="truncate">{set.set_creator}</span>
      </Link>
    </div>
  );
}

// The sets made or updated on MediUX lately for items on the media server, in a carousel
export function HomeNewSets({ newSets, setApi }: { newSets: HomeNewSetsData; setApi: (api: CarouselApi) => void }) {
  if (newSets.error) {
    return (
      <p className="text-sm text-muted-foreground">
        Couldn&apos;t get the new sets from <MediuxLink />: {newSets.error}
      </p>
    );
  }
  return (
    <HomeCarousel setApi={setApi}>
      {newSets.sets.map((set) => (
        <HomeCarouselItem key={set.set_id}>
          <NewSetCard set={set} />
        </HomeCarouselItem>
      ))}
    </HomeCarousel>
  );
}
