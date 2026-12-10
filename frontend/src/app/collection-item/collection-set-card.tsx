import CollectionsDownloadModal from "@/app/collection-item/collection-download-modal";
import type { CollectionItem } from "@/app/collections/page";
import { formatLastUpdatedDate } from "@/helper/format-date-last-updates";
import { makePlural } from "@/helper/make_plural";
import { Check, Download, User } from "lucide-react";

import { Link } from "react-router";

import { AssetImage } from "@/components/shared/asset-image";
import { FavoriteRankBadge } from "@/components/shared/favorite-rank-badge";
import { formatNumber } from "@/components/statistics/format";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";

import { cn } from "@/lib/cn";

import type { CollectionItemSetRef } from "@/types/media-and-posters/sets";

type CollectionSetCardProps = {
  collectionItem: CollectionItem;
  set: CollectionItemSetRef;
  showDownloadCount?: boolean; // Shows how many times the set was downloaded on MediUX
};

// CollectionSetCard is a collection set as a tile, like the Media Item page's movie sets: its images, then its details
export function CollectionSetCard({ collectionItem, set, showDownloadCount = false }: CollectionSetCardProps) {
  const poster = set.images.find((image) => image.type === "collection_poster");
  const backdrop = set.images.find((image) => image.type === "collection_backdrop");
  const savedTypes = set.saved_collection_types ?? [];
  const isSaved = savedTypes.length > 0;
  const updated = formatLastUpdatedDate(set.date_updated, set.date_created || set.images[0]?.modified || "");
  const imageTypes = [poster && "Poster", backdrop && "Backdrop"].filter(Boolean).join(" • ");

  return (
    <div
      className={cn(
        "flex h-full flex-col gap-3 rounded-2xl border bg-secondary/40 p-2 sm:p-3",
        isSaved ? "border-[var(--primary-dynamic)]" : "border-border"
      )}
    >
      {/* Images */}
      <div className="flex flex-col gap-2">
        {poster && <AssetImage image={poster} imageType="mediux" aspect="poster" className="w-full" />}
        {backdrop && <AssetImage image={backdrop} imageType="mediux" aspect="backdrop" className="w-full" />}
      </div>

      {/* Details */}
      <div className="flex min-w-0 flex-col gap-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-sm font-semibold leading-snug">{set.title}</span>
          {isSaved && (
            <span
              className="inline-flex h-6 items-center gap-1 rounded-full bg-[var(--primary-dynamic)] px-2.5 text-xs font-bold text-primary-foreground"
              title={`The collection's ${savedTypes
                .map((type) => (type === "collection_poster" ? "poster" : "backdrop"))
                .join(" and ")} from this set ${savedTypes.length > 1 ? "are" : "is"} saved`}
            >
              <Check className="h-3 w-3" strokeWidth={3} />
              Saved
            </span>
          )}
        </div>

        <div className="flex min-w-0 items-center gap-x-2 text-sm text-muted-foreground">
          <Avatar className="h-5 w-5 rounded-full">
            <AvatarImage src={`/api/images/mediux/avatar?username=${set.creator}`} className="h-5 w-5" />
            <AvatarFallback>
              <User className="h-3.5 w-3.5" />
            </AvatarFallback>
          </Avatar>
          <Link
            to={`/creator/${set.creator}`}
            className="font-medium text-foreground/90 hover:underline cursor-pointer truncate"
          >
            {set.creator}
          </Link>
          <FavoriteRankBadge username={set.creator} />
        </div>

        <p className="text-sm text-muted-foreground">Updated {updated.charAt(0).toLowerCase() + updated.slice(1)}</p>
        {imageTypes && <p className="text-sm text-muted-foreground">{imageTypes}</p>}
        {showDownloadCount && (
          <p className="text-sm text-muted-foreground">
            {formatNumber(set.download_count)} {makePlural(set.download_count, "download")}
          </p>
        )}
      </div>

      <div className="mt-auto">
        <CollectionsDownloadModal
          item={collectionItem}
          set={set}
          trigger={
            <Button className="h-9 w-full gap-2 bg-[var(--primary-dynamic)] font-semibold text-primary-foreground hover:bg-[var(--primary-dynamic)]/90 cursor-pointer">
              <Download className="h-4 w-4" />
              Download
            </Button>
          }
        />
      </div>
    </div>
  );
}
