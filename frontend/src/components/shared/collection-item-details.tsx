import type { CollectionItem } from "@/app/collections/page";
import type { ItemPageLink } from "@/services/mediaserver/get-media-item-details";
import { ChevronDown, Film } from "lucide-react";

import { useEffect, useRef, useState } from "react";

import { AssetImage } from "@/components/shared/asset-image";
import { CollectionMediaItemsCarousel } from "@/components/shared/collection-media-items-carousel";
import { MediaItemRatings } from "@/components/shared/media-item-ratings";
import { Button } from "@/components/ui/button";
import { H1 } from "@/components/ui/typography";

import { cn } from "@/lib/cn";

type CollectionItemDetailsProps = {
  collectionItem: CollectionItem;
  collectionTMDBID?: string; // The TMDB collection its sets are from, for its TMDB and MediUX pages
  itemPageLinks?: ItemPageLink[]; // The collection's page on the main media server
};

// CollectionItemDetails is the Collection Item page's header, laid out like the Media Item page's
export function CollectionItemDetails({ collectionItem, collectionTMDBID, itemPageLinks }: CollectionItemDetailsProps) {
  const title = collectionItem.title || "";
  const summary = collectionItem.summary || "";
  const movies = Array.isArray(collectionItem.media_items) ? collectionItem.media_items : [];
  const years = movies.map((item) => item.year).filter((year) => year > 0);
  const minYear = years.length > 0 ? Math.min(...years) : 0;
  const maxYear = years.length > 0 ? Math.max(...years) : 0;
  const movieCount = movies.length || collectionItem.child_count || 0;

  const [isSummaryOpen, setIsSummaryOpen] = useState(false);
  const [isSummaryClamped, setIsSummaryClamped] = useState(false);
  const [showMovies, setShowMovies] = useState(false);
  const summaryRef = useRef<HTMLParagraphElement>(null);
  // The poster loads once for each collection, not again on every render
  const [posterVersion, setPosterVersion] = useState(Date.now);

  // More shows when the summary is cut off
  useEffect(() => {
    const element = summaryRef.current;
    if (!element || isSummaryOpen) return;
    const check = () => setIsSummaryClamped(element.scrollHeight > element.clientHeight + 1);
    check();
    const observer = new ResizeObserver(check);
    observer.observe(element);
    return () => observer.disconnect();
  }, [summary, isSummaryOpen]);

  // The summary and movies start closed for another collection, and its poster is loaded
  useEffect(() => {
    setIsSummaryOpen(false);
    setShowMovies(false);
    setPosterVersion(Date.now());
  }, [collectionItem.rating_key]);

  // The year range is on its own line under the movie count and library
  const yearRange = minYear ? (minYear === maxYear ? `${minYear}` : `${minYear} – ${maxYear}`) : "";
  const details: string[] = [];
  if (movieCount > 0) details.push(`${movieCount} ${movieCount === 1 ? "movie" : "movies"}`);
  if (collectionItem.library_title) details.push(collectionItem.library_title);

  return (
    <div className="pt-24 lg:pt-36">
      <div className="grid grid-cols-[120px_minmax(0,1fr)] gap-x-4 gap-y-5 sm:grid-cols-[160px_minmax(0,1fr)] lg:grid-cols-[220px_minmax(0,1fr)] lg:gap-x-9">
        {/* Poster */}
        <div className="self-end lg:row-span-2">
          <AssetImage
            image={`/api/images/media/collection?rating_key=${collectionItem.rating_key}&image_type=poster&cb=${posterVersion}`}
            imageType="url"
            className="w-full h-auto rounded-xl shadow-2xl shadow-black/50 select-none"
          />
        </div>

        {/* Title, details and links */}
        <div className="flex min-w-0 flex-col gap-2 self-end lg:gap-3">
          <H1 className={cn("mb-0 leading-tight", title.length > 28 ? "text-2xl lg:text-5xl" : "text-3xl lg:text-6xl")}>
            {title}
          </H1>
          {(details.length > 0 || yearRange) && (
            <div className="flex flex-col gap-1 text-sm text-muted-foreground lg:text-base">
              {details.length > 0 && (
                <p className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  {details.map((detail, index) => (
                    <span key={detail} className="contents">
                      {index > 0 && <span aria-hidden="true">·</span>}
                      <span>{detail}</span>
                    </span>
                  ))}
                </p>
              )}
              {yearRange && <p>{yearRange}</p>}
            </div>
          )}
          {/* The media server, and the collection on TMDB and MediUX */}
          <MediaItemRatings
            guids={collectionTMDBID ? [{ provider: "tmdb", id: collectionTMDBID }] : []}
            mediaItemType="collection"
            title={title}
            itemPageLinks={itemPageLinks}
          />
        </div>

        {/* Summary and movies, under the poster on a phone */}
        <div className="col-span-2 flex min-w-0 flex-col gap-4 empty:hidden lg:col-span-1 lg:col-start-2">
          {summary && (
            <div className="flex max-w-[60ch] flex-col items-start gap-1">
              <p
                ref={summaryRef}
                className={cn("text-base leading-relaxed text-foreground/90", !isSummaryOpen && "line-clamp-3")}
              >
                {summary}
              </p>
              {(isSummaryClamped || isSummaryOpen) && (
                <button
                  type="button"
                  className="text-sm font-semibold text-[var(--primary-dynamic)] hover:underline cursor-pointer"
                  onClick={() => setIsSummaryOpen((open) => !open)}
                >
                  {isSummaryOpen ? "Less" : "More"}
                </button>
              )}
            </div>
          )}

          {movies.length > 0 && (
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <Button
                variant="ghost"
                size="sm"
                className="h-8 gap-1.5 px-0 has-[>svg]:px-0 text-muted-foreground cursor-pointer hover:bg-transparent hover:text-foreground dark:hover:bg-transparent"
                aria-expanded={showMovies}
                onClick={() => setShowMovies((open) => !open)}
              >
                <Film className="h-4 w-4" />
                {showMovies ? "Hide movies" : `Show ${movies.length} ${movies.length === 1 ? "movie" : "movies"}`}
                <ChevronDown className={cn("h-4 w-4 transition-transform", showMovies && "rotate-180")} />
              </Button>
            </div>
          )}
        </div>
      </div>

      {/* The collection's movies */}
      {showMovies && movies.length > 0 && (
        <div className="mt-6">
          <CollectionMediaItemsCarousel mediaItems={movies} />
        </div>
      )}
    </div>
  );
}
