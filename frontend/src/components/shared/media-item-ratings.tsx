import { mediuxTitleURL, useMediuxSiteLink } from "@/helper/mediux-links";
import type { ItemPageLink } from "@/services/mediaserver/get-media-item-details";

import { MediuxLogo } from "@/components/shared/mediux-logo";

import { cn } from "@/lib/cn";
import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";

import type { Guid } from "@/types/media-and-posters/media-item-and-library";

interface ProviderInfo {
  id: string;
  rating: string;
  logoUrl: string;
  linkUrl: string;
}

const providerLogoMap: {
  [key: string]: { logoUrl: string; urlPrefix: string };
} = {
  imdb: {
    logoUrl: "/imdb-logo.svg",
    urlPrefix: "https://www.imdb.com/title/",
  },
  tmdb: {
    logoUrl: "/tmdb-logo.svg",
    urlPrefix: "https://www.themoviedb.org/movie/",
  },
  tvdb: {
    logoUrl: "/tvdb-logo.svg",
    urlPrefix: "https://thetvdb.com/dereferrer/",
  },
  rottentomatoes: {
    logoUrl: "/rottentomatoes-logo.png",
    urlPrefix: "https://www.rottentomatoes.com/",
  },
  community: {
    logoUrl: "",
    urlPrefix: "",
  },
};

// Each media server's logo
const mediaServerLogoMap: { [mediaServerType: string]: string } = {
  Plex: "/plex-logo.svg",
  Silo: "/silo-logo.svg",
  Emby: "/emby-logo.svg",
  Jellyfin: "/jellyfin-logo.svg",
};

type MediaItemRatingsProps = {
  guids: Guid[];
  mediaItemType: string;
  title: string;
  serverType?: string;
  itemPageLinks?: ItemPageLink[]; // The item's page on each media server that has it, the main one first
};

// On a phone each logo has its score under it, so they all fit on one row
const RATING = "inline-flex h-8 items-center gap-2 max-sm:h-auto max-sm:flex-col max-sm:gap-1";
// The logo's box, the same height on a phone so the scores line up
const LOGO_BOX = "inline-flex items-center max-sm:h-[22px]";

// How wide each logo's drawing is for its height, the empty space around it in the file is cut off
const LOGO_RATIOS: { [logoUrl: string]: number } = {
  "/imdb-logo.svg": 2.47,
  "/tmdb-logo.svg": 1.39,
  "/tvdb-logo.svg": 1.84,
  "/rottentomatoes-logo.png": 3.45,
  "/plex-logo.svg": 0.58,
  "/silo-logo.svg": 1,
  "/emby-logo.svg": 1,
  "/jellyfin-logo.svg": 1,
};

// Every logo covers about the same area, so wide and square logos look the same size
const LOGO_AREA = 480;

// The size a logo is drawn at so it covers about LOGO_AREA, like the others
const logoSize = (ratio: number) => {
  const height = Math.min(22, Math.max(13, Math.sqrt(LOGO_AREA / ratio)));
  return { width: height * ratio, height };
};

// The MediUX mark's width for its height, without the space above and below it
const MEDIUX_LOGO_RATIO = 85.124537 / 37;

// RatingLogo is a logo sized to look like the others
function RatingLogo({ src, alt }: { src: string; alt: string }) {
  const { width, height } = logoSize(LOGO_RATIOS[src] ?? 1);
  return (
    <img
      src={src}
      alt={alt}
      width={Math.round(width)}
      height={Math.round(height)}
      className="shrink-0 select-none"
      style={{ width, height, objectFit: "cover" }}
      draggable={false}
    />
  );
}

// The names of the rating providers, for the logos
const PROVIDER_NAMES: { [provider: string]: string } = {
  imdb: "IMDb",
  tmdb: "TMDB",
  tvdb: "TVDB",
  rottentomatoes: "Rotten Tomatoes",
};

export function MediaItemRatings({ guids, mediaItemType, title, serverType, itemPageLinks }: MediaItemRatingsProps) {
  const { status } = useOnboardingStore();
  // Every media server that has the item, the main one first with your rating. Without links, the main one's logo alone.
  const mainType =
    serverType && mediaServerLogoMap[serverType] ? serverType : (status?.current_setup?.media_server?.type ?? "");
  const servers: ItemPageLink[] = (
    itemPageLinks?.length ? itemPageLinks : [{ server_name: "", server_type: mainType, url: "", main: true }]
  ).filter((server) => mediaServerLogoMap[server.server_type]);
  const userRating = guids?.find((g) => g.provider === "user")?.rating || "";
  const mediuxSiteLink = useMediuxSiteLink();
  const tmdbID = guids?.find((g) => g.provider === "tmdb")?.id;
  const mediuxURL = tmdbID ? mediuxTitleURL(mediuxSiteLink, mediaItemType, tmdbID) : "";

  const guidMap: { [provider: string]: ProviderInfo } = {};

  const convertTitleToSlug = (title: string): string => {
    return title
      .toLowerCase()
      .replace(/[^a-z0-9\s-]/g, "") // Remove special characters
      .replace(/\s+/g, "_"); // Replace spaces with underscores
  };

  guids.forEach((guid: Guid) => {
    if (guid.provider && guid.provider !== "user") {
      const providerInfo = providerLogoMap[guid.provider];
      if (providerInfo) {
        guidMap[guid.provider] = {
          id: guid.id || "",
          rating: guids.find((g) => g.provider === guid.provider)?.rating || "",
          logoUrl: providerInfo.logoUrl,
          linkUrl:
            guid.provider === "tvdb"
              ? `https://www.thetvdb.com/dereferrer/${mediaItemType === "show" ? "series" : "movie"}/${guid.id}`
              : guid.provider === "tmdb"
                ? mediaItemType === "show"
                  ? `https://www.themoviedb.org/tv/${guid.id}`
                  : mediaItemType === "collection"
                    ? `https://www.themoviedb.org/collection/${guid.id}`
                    : `https://www.themoviedb.org/movie/${guid.id}`
                : guid.provider === "rottentomatoes"
                  ? `https://www.rottentomatoes.com/${mediaItemType === "show" ? "tv" : "m"}/${convertTitleToSlug(title)}`
                  : guid.provider === "imdb"
                    ? `https://www.imdb.com/title/${guid.id}`
                    : guid.provider === "community"
                      ? ""
                      : // Default case for any other provider
                        `${providerInfo.urlPrefix}${guid.id}`,
        };
      }
    }
  });

  return (
    // A collection's few logos sit together on a phone, an item's spread across it
    <div
      className={cn(
        "flex flex-wrap items-center gap-x-5 gap-y-2 max-sm:flex-nowrap max-sm:items-start",
        mediaItemType === "collection" ? "max-sm:gap-x-5" : "max-sm:justify-between max-sm:gap-x-2"
      )}
    >
      {/* The media servers, set apart from the ratings on wider screens */}
      {servers.length > 0 && (
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 max-sm:contents sm:border-r sm:border-border/60 sm:pr-5">
          {servers.map((server) => {
            const name = server.server_name || server.server_type;
            // Two servers of the same type need their names to tell them apart
            const showName = servers.filter((other) => other.server_type === server.server_type).length > 1;
            const logo = (
              <>
                <RatingLogo src={mediaServerLogoMap[server.server_type]} alt={name} />
                {showName && <span className="text-xs font-medium text-muted-foreground">{name}</span>}
              </>
            );
            return (
              <div key={`${server.server_type}-${name}-${server.url}`} className={RATING}>
                {server.url ? (
                  <a
                    href={server.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    title={`Open in ${name}`}
                    className={cn(LOGO_BOX, "gap-1.5")}
                  >
                    {logo}
                  </a>
                ) : (
                  <span className={cn(LOGO_BOX, "gap-1.5")}>{logo}</span>
                )}
                {server.main && userRating && (
                  <span className="text-sm font-semibold max-sm:text-xs">{userRating}</span>
                )}
              </div>
            );
          })}
        </div>
      )}
      {Object.entries(guidMap).map(([provider, info]) => (
        <div key={provider} className={RATING}>
          {provider === "community" ? (
            <>
              {/* Display a star icon with the rating */}
              <span className={cn(LOGO_BOX, "text-sm")}>
                <svg xmlns="http://www.w3.org/2000/svg" width="17" height="17" fill="currentColor" viewBox="0 0 16 16">
                  <path d="M3.612 15.443c-.396.198-.86-.106-.746-.592l.83-4.73L.173 6.765c-.329-.32-.158-.888.283-.95l4.898-.696 2.189-4.327c.197-.39.73-.39.927 0l2.189 4.327 4.898.696c.441.062.612.63.282.95l-3.522 3.356.83 4.73c.114.486-.35.79-.746.592L8 13.187l-4.389 2.256z" />
                </svg>
              </span>
              <span className="text-sm font-semibold max-sm:text-xs">{info.rating}</span>
            </>
          ) : (
            <>
              <a href={info.linkUrl!} target="_blank" rel="noopener noreferrer" className={LOGO_BOX}>
                <RatingLogo src={info.logoUrl} alt={PROVIDER_NAMES[provider] ?? provider} />
              </a>
              {/* Only display rating if it exists */}
              {info.rating && <span className="text-sm font-semibold max-sm:text-xs">{info.rating}</span>}
            </>
          )}
        </div>
      ))}

      {tmdbID && mediuxURL && (
        <a href={mediuxURL} target="_blank" rel="noopener noreferrer" aria-label="MediUX" className={RATING}>
          <span className={LOGO_BOX}>
            <MediuxLogo tight className="select-none" style={logoSize(MEDIUX_LOGO_RATIO)} />
          </span>
        </a>
      )}
    </div>
  );
}
