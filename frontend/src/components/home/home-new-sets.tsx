import { formatTimeAgo } from "@/helper/format-date-last-updates";
import { mediuxSetURL, mediuxTitleURL, useMediuxSiteLink } from "@/helper/mediux-links";
import { ImageOff } from "lucide-react";

import { type ReactNode, useId } from "react";
import { Link } from "react-router";

import { HomeCarousel, HomeCarouselItem } from "@/components/home/home-carousel";
import { AssetImage } from "@/components/shared/asset-image";
import { FavoriteRankBadge } from "@/components/shared/favorite-rank-badge";
import { MediuxLink } from "@/components/shared/mediux-link";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import type { CarouselApi } from "@/components/ui/carousel";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

import { cn } from "@/lib/cn";
import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { useHomeSectionsStore } from "@/lib/stores/page-store-home-sections";

import type { HomeNewSet, HomeNewSets as HomeNewSetsData } from "@/types/home";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

// Older saved answers don't say, and only had items in the library
const inLibrary = (set: HomeNewSet) => set.in_library ?? true;

// The title the set is for, with the year when it's known
export const newSetTitle = (set: HomeNewSet) => {
  if (inLibrary(set)) return set.item.title;
  const title = set.item_title || set.set_title;
  return set.item_year ? `${title} (${set.item_year})` : title;
};

// The set's own image in a poster frame, else the item's poster
function NewSetImage({ set }: { set: HomeNewSet }) {
  const image = set.image;
  if (!image && !inLibrary(set)) {
    return (
      <div className="flex aspect-[2/3] w-full items-center justify-center text-muted-foreground">
        <ImageOff className="h-6 w-6" />
      </div>
    );
  }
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

const cardClass =
  "group flex w-full flex-col gap-2 rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[var(--primary-dynamic)]";

// The item's page at the set, or the set on MediUX when the item isn't in the library
function NewSetLink({ set, children }: { set: HomeNewSet; children: ReactNode }) {
  const setMediaItem = useMediaStore((state) => state.setMediaItem);
  const site = useMediuxSiteLink();
  if (!inLibrary(set)) {
    return (
      <a
        href={mediuxSetURL(site, set.set_type, set.set_id)}
        target="_blank"
        rel="noopener noreferrer"
        title={`${set.set_title} on MediUX`}
        className={cardClass}
      >
        {children}
      </a>
    );
  }
  return (
    <Link
      to={`/media-item/#set-${encodeURIComponent(set.set_id)}`}
      onClick={() => setMediaItem(set.item as MediaItem)}
      title={set.set_title}
      className={cardClass}
    >
      {children}
    </Link>
  );
}

// The title's page on MediUX with all its sets, for an item that isn't in the library
function NewSetTitleLink({ set, children }: { set: HomeNewSet; children: ReactNode }) {
  const site = useMediuxSiteLink();
  if (!set.item_tmdb_id) return <NewSetLink set={set}>{children}</NewSetLink>;
  return (
    <a
      href={mediuxTitleURL(site, set.set_type, set.item_tmdb_id)}
      target="_blank"
      rel="noopener noreferrer"
      title={`All ${newSetTitle(set)} sets on MediUX`}
      className={cardClass}
    >
      {children}
    </a>
  );
}

const badgeClass =
  "inline-flex h-5 items-center rounded-full bg-black/70 px-1.5 text-[11px] font-semibold backdrop-blur-sm";

// One new set, opening its item's page at the set
export function NewSetCard({ set }: { set: HomeNewSet }) {
  const title = newSetTitle(set);

  const image = (
    <div className="relative overflow-hidden rounded-xl bg-secondary/40 shadow-md shadow-black/30 ring-1 ring-white/5 transition duration-300 group-hover:-translate-y-1 group-hover:ring-[var(--primary-dynamic)]/60">
      <NewSetImage set={set} />
      <div className="absolute inset-x-1.5 top-1.5 flex flex-wrap gap-1">
        {set.set_type === "collection" && <span className={cn(badgeClass, "text-violet-300")}>Collection Set</span>}
        {set.saved && <span className={cn(badgeClass, "text-green-400")}>Saved</span>}
        {!inLibrary(set) && <span className={cn(badgeClass, "text-amber-300")}>Not in library</span>}
      </div>
    </div>
  );

  const details = (
    <div className="flex min-w-0 flex-col gap-1 px-0.5">
      <span
        title={title}
        className="truncate text-[13px] font-semibold leading-snug transition-colors group-hover:text-[var(--primary-dynamic)] sm:text-sm"
      >
        {title}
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
        <span className="truncate">{formatTimeAgo(set.updated_at)}</span>
      </span>
    </div>
  );

  return (
    <div className="flex w-full flex-col gap-1">
      {/* The image and title open the set, or for an item not in the library the title opens all its sets */}
      {inLibrary(set) ? (
        <NewSetLink set={set}>
          {image}
          {details}
        </NewSetLink>
      ) : (
        <div className="flex flex-col gap-2">
          <NewSetLink set={set}>{image}</NewSetLink>
          <NewSetTitleLink set={set}>{details}</NewSetTitleLink>
        </div>
      )}

      {/* The creator, opening their page */}
      <Link
        to={`/creator/${set.set_creator}`}
        className="flex min-w-0 items-center gap-1.5 self-start px-0.5 text-xs text-muted-foreground hover:text-foreground hover:underline"
      >
        <Avatar className="h-4 w-4 shrink-0">
          <AvatarImage src={`/api/images/mediux/avatar?username=${set.set_creator}`} />
          <AvatarFallback className="text-[8px]">{set.set_creator.slice(0, 1).toUpperCase()}</AvatarFallback>
        </Avatar>
        <span className="truncate">{set.set_creator}</span>
        <FavoriteRankBadge username={set.set_creator} />
      </Link>
    </div>
  );
}

// Favorite creators' sets first, or newest first, the same on the Dashboard and the New Sets page
export function FavoritesFirstSwitch({ onChange }: { onChange?: () => void }) {
  const id = useId();
  const favoritesFirst = useHomeSectionsStore((state) => state.newSetsFavoritesFirst);
  const setFavoritesFirst = useHomeSectionsStore((state) => state.setNewSetsFavoritesFirst);
  return (
    <div className="flex items-center gap-2">
      <Switch
        id={id}
        checked={favoritesFirst}
        onCheckedChange={(checked) => {
          setFavoritesFirst(checked);
          onChange?.();
        }}
        className="cursor-pointer"
      />
      <Label htmlFor={id} className="cursor-pointer text-sm whitespace-nowrap">
        Favorites first
      </Label>
    </div>
  );
}

// Why MediUX's feed couldn't be read
export function NewSetsError({ error }: { error: string }) {
  return (
    <p className="text-sm text-muted-foreground">
      Couldn&apos;t get the new sets from <MediuxLink />: {error}
    </p>
  );
}

// The sets made or updated on MediUX lately, in a carousel
export function HomeNewSets({ newSets, setApi }: { newSets: HomeNewSetsData; setApi: (api: CarouselApi) => void }) {
  if (newSets.error) {
    return <NewSetsError error={newSets.error} />;
  }
  if (newSets.sets.length === 0) {
    return <p className="text-sm text-muted-foreground">No new sets in the last {newSets.days} days.</p>;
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
