import type { CollectionItem } from "@/app/collections/page";
import { formatDateAndTime, formatLastUpdatedDate } from "@/helper/format-date-last-updates";
import { formatDownloadSize } from "@/helper/format-download-size";
import { downloadImageFileForMediaItem } from "@/services/downloads/download-image";
import { decode, isBlurhashValid } from "blurhash";
import { Check, Download, Link2, X } from "lucide-react";
import { toast } from "sonner";

import { useMemo, useRef, useState } from "react";

import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { Skeleton } from "@/components/ui/skeleton";

import { cn } from "@/lib/cn";
import { copyText } from "@/lib/copy-text";
import { type AspectRatio, getAspectRatioClass, getImageSizes, resizedImage, resizedSrcSet } from "@/lib/image-sizes";
import { log } from "@/lib/logger";
import { mediuxImageURL } from "@/lib/mediux-image-url";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";
import type { CollectionItemImageFile, ImageFile, IncludedItem } from "@/types/media-and-posters/sets";

interface AssetImageProps {
  image: ImageFile | MediaItem | CollectionItem | string | CollectionItemImageFile;
  imageType: "item" | "collection" | "mediux" | "url";
  aspect?: AspectRatio;
  className?: string;
  imageClassName?: string;
  priority?: boolean;
  matchedToItem?: boolean;
  includedItems?: { [key: string]: IncludedItem };
  frame?: boolean; // The rounded border around the image, off when the image is in its own frame
}

/**
 * Decodes a blurhash string to a data URL using canvas
 * @param blurhash The blurhash string (3x3 components, ~15-20 chars)
 * @returns Data URL string ready for blurDataURL prop, or undefined on error
 */
function decodeBlurhashToDataURL(blurhash: string): string | undefined {
  try {
    // Debug: Warn if blurhash is longer than expected for 3x3 components (~15-20 chars)
    if (blurhash.length > 30) {
      log(
        "WARN",
        "AssetImage",
        "decodeBlurhashToDataURL",
        `Large blurhash detected (${blurhash.length} chars). Expected 3x3 components (~15-20 chars).`
      );
    }

    // Some blurhash strings from MediUX are malformed, so skip the blur placeholder for those
    const validation = isBlurhashValid(blurhash);
    if (!validation.result) {
      log("INFO", "AssetImage", "decodeBlurhashToDataURL", `Skipping invalid blurhash: ${validation.errorReason}`);
      return undefined;
    }

    // Decode blurhash to pixel data (2x2 for absolute minimal size)
    // For blur placeholders, very small dimensions are sufficient
    const width = 2;
    const height = 2;
    const pixels = decode(blurhash, width, height);

    // Create canvas and draw pixels
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");
    if (!ctx) {
      throw new Error("Failed to get canvas context");
    }

    // Create ImageData from pixels and draw to canvas
    const imageData = ctx.createImageData(width, height);
    imageData.data.set(pixels);
    ctx.putImageData(imageData, 0, 0);

    // PNG is typically smaller than JPEG for very small images
    return canvas.toDataURL("image/png");
  } catch (error) {
    log("ERROR", "AssetImage", "decodeBlurhashToDataURL", "Failed to decode blurhash", error);
    return undefined;
  }
}

export function AssetImage({
  image,
  imageType,
  aspect = "poster",
  className,
  imageClassName,
  priority = false,
  matchedToItem = false,
  includedItems,
  frame = true,
}: AssetImageProps) {
  const [imageLoaded, setImageLoaded] = useState(false);
  const [imageError, setImageError] = useState(false);

  const showDateModified = useUserPreferencesStore((state) => state.showDateModified);

  const [showInfo, setShowInfo] = useState(false);
  // Small backdrops and titlecards, like on a phone, show the info in a panel under the image
  const [infoInPanel, setInfoInPanel] = useState(false);
  const frameRef = useRef<HTMLDivElement>(null);

  // Decode blurhash string to data URL client-side
  const blurDataURL = useMemo(() => {
    const blurhash = typeof image === "object" && "blurhash" in image ? image.blurhash : undefined;
    if (!blurhash) return undefined;
    return decodeBlurhashToDataURL(blurhash);
  }, [image]);

  let imageSrc = "";
  if (imageType === "url") {
    imageSrc = image as string;
  } else if (imageType === "mediux") {
    const mediuxImage = image as ImageFile;
    imageSrc = mediuxImageURL(
      mediuxImage,
      undefined,
      includedItems?.[mediuxImage.item_tmdb_id]?.media_item?.library_title
    );
  } else if (imageType === "item") {
    imageSrc = `/api/images/media/item?rating_key=${(image as MediaItem).rating_key}&image_type=${aspect}`;
  } else if (imageType === "collection") {
    imageSrc = `/api/images/media/collection?rating_key=${(image as CollectionItem).rating_key}&image_type=${aspect}&index=${(image as CollectionItem).index}`;
  }

  const handleDoubleClick = (e: React.MouseEvent<HTMLDivElement>) => {
    if (imageType !== "mediux") return;
    setInfoInPanel(aspect !== "poster" && e.currentTarget.getBoundingClientRect().width < 240);
    setShowInfo((prev) => !prev);
  };

  const handleDownloadClick = async () => {
    if (imageType !== "mediux") return;
    if (!isMediuxImage(image)) return;
    if (!includedItems?.[image.item_tmdb_id]?.media_item?.rating_key) return;

    const downloadName = imageDownloadName(image, includedItems[image.item_tmdb_id].media_item.title);

    toast.loading(`Downloading ${downloadName}...`, { id: "download", duration: 4000 });
    try {
      const resp = await downloadImageFileForMediaItem(
        image,
        includedItems[image.item_tmdb_id].media_item,
        downloadName
      );
      if (resp.status === "error") {
        throw new Error(resp.error?.message || "Unknown error");
      }
      toast.success(`Downloaded ${downloadName} successfully!`, { id: "download", duration: 4000 });
    } catch (error) {
      toast.error(`Failed to download ${downloadName}: ${error instanceof Error ? error.message : "Unknown error"}`, {
        id: "download",
        duration: 4000,
      });
    }
  };

  const isMediuxImage = (img: AssetImageProps["image"]): img is ImageFile =>
    typeof img === "object" && img !== null && "type" in img;

  // The item's title, from MediUX when it isn't in the library
  const includedItem = isMediuxImage(image) ? includedItems?.[image.item_tmdb_id] : undefined;
  const itemTitle = includedItem?.media_item?.title || includedItem?.mediux_info?.title || "";
  const itemInLibrary = !!includedItem?.media_item?.rating_key;

  const imageContent = (
    <>
      {!imageError ? (
        <img
          src={resizedImage(imageSrc, 640)}
          srcSet={resizedSrcSet(imageSrc)}
          alt={typeof image === "string" ? `${image} ${aspect}` : "id" in image ? image.id : ""}
          sizes={getImageSizes(aspect)}
          className={cn(
            "absolute inset-0 size-full object-cover",
            "border border-transparent hover:border-primary-dynamic/30",
            "rounded-sm",
            "transition-all duration-300",
            imageClassName
          )}
          loading={priority ? "eager" : "lazy"}
          fetchPriority={priority ? "high" : undefined}
          decoding="async"
          draggable={false}
          style={{
            userSelect: "none",
            // The blurred preview shows until the image loads
            ...(blurDataURL && !imageLoaded
              ? { backgroundImage: `url(${blurDataURL})`, backgroundSize: "cover", backgroundPosition: "center" }
              : undefined),
          }}
          onLoad={() => setImageLoaded(true)}
          onError={() => setImageError(true)}
        />
      ) : (
        <div
          className={cn(
            "flex items-center justify-center w-full h-full bg-muted text-muted-foreground",
            getAspectRatioClass(aspect)
          )}
        >
          <div className="flex flex-col items-center">
            <span className="text-xs">No Image Available</span>
            <img
              src="/aura_logo.svg"
              alt="aura Logo"
              width={40}
              height={40}
              className="mt-1 opacity-70"
              draggable={false}
            />
          </div>

          <Skeleton className={cn("absolute inset-0 rounded-md animate-pulse", getAspectRatioClass(aspect))} />
        </div>
      )}
      {/* Overlay that fades out when image loads, revealing the sharp image underneath */}
      {blurDataURL && !imageLoaded && !imageError && (
        <Skeleton className={cn("absolute inset-0 rounded-md animate-pulse", getAspectRatioClass(aspect))} />
      )}
    </>
  );

  const canShowInfo = imageType === "mediux" && isMediuxImage(image) && !!includedItem;
  const info = (panel: boolean) =>
    canShowInfo && (
      <ImageInfo
        image={image as ImageFile}
        itemTitle={itemTitle}
        compact={!panel && aspect !== "poster"}
        panel={panel}
        onDownload={itemInLibrary ? () => void handleDownloadClick() : undefined}
        onClose={() => setShowInfo(false)}
      />
    );

  return (
    <div className={className}>
      <Popover open={showInfo && infoInPanel} onOpenChange={(open) => !open && setShowInfo(false)}>
        <PopoverAnchor asChild>
          <div
            ref={frameRef}
            className={cn(
              "relative overflow-hidden transition-all duration-300 group",
              frame && "rounded-md border border-primary-dynamic/40 hover:border-primary-dynamic",
              showInfo && infoInPanel && "ring-2 ring-[var(--primary-dynamic)]",
              getAspectRatioClass(aspect)
            )}
            onDoubleClick={
              matchedToItem &&
              imageType === "mediux" &&
              includedItems &&
              isMediuxImage(image) &&
              includedItems[image.item_tmdb_id] &&
              !image.type.startsWith("collection")
                ? handleDoubleClick
                : undefined
            }
          >
            {imageContent}
            {showInfo && !infoInPanel && info(false)}
          </div>
        </PopoverAnchor>
        {showInfo && infoInPanel && (
          <PopoverContent
            side="bottom"
            align="start"
            className="w-64 border-white/10 bg-black/90 p-3 text-white backdrop-blur-md"
            // Tapping the image again is the double click closing it, not a tap outside
            onInteractOutside={(e) => {
              if (frameRef.current?.contains(e.target as Node)) e.preventDefault();
            }}
          >
            {info(true)}
          </PopoverContent>
        )}
      </Popover>
      {imageType === "mediux" && showDateModified && (
        <div className="mt-1 text-xs text-white/80 text-center w-full">
          {typeof image === "object" && "modified" in image ? formatDateAndTime(image.modified) : ""}
        </div>
      )}
    </div>
  );
}

// What the image is, like Season 2 Poster
function imageTypeLabel(image: ImageFile) {
  switch (image.type) {
    case "poster":
      return "Poster";
    case "backdrop":
      return "Backdrop";
    case "season_poster":
      return image.season_number !== undefined ? `Season ${image.season_number} Poster` : "Season Poster";
    case "special_season_poster":
      return "Specials Poster";
    case "titlecard":
      return `S${image.season_number} · E${image.episode_number} Titlecard`;
    default:
      return "Image";
  }
}

// The name a downloaded image is saved with
function imageDownloadName(image: ImageFile, itemTitle: string) {
  switch (image.type) {
    case "poster":
      return `${itemTitle} Poster`;
    case "backdrop":
      return `${itemTitle} Backdrop`;
    case "season_poster":
      return image.season_number !== undefined
        ? `${itemTitle} Season ${image.season_number} Poster`
        : `Image_${image.id}`;
    case "special_season_poster":
      return `${itemTitle} Special Season Poster`;
    case "titlecard":
      return image.title
        ? `${itemTitle} S${image.season_number}E${image.episode_number} Titlecard`
        : `Image_${image.id}`;
    default:
      return `Image_${image.id}`;
  }
}

// Stops a click or double click inside the info from reaching the image or the card
const stop = (e: React.SyntheticEvent) => e.stopPropagation();

// The image's details over it, shown by double clicking the image
function ImageInfo({
  image,
  itemTitle,
  compact,
  panel = false,
  onDownload,
  onClose,
}: {
  image: ImageFile;
  itemTitle: string;
  compact: boolean; // Backdrops and titlecards are short, so the details take less room
  panel?: boolean; // In a panel under the image, not over it
  onDownload?: () => void;
  onClose: () => void;
}) {
  const [copied, setCopied] = useState(false);

  const title = image.type === "titlecard" && image.title ? image.title : itemTitle;
  const modified = image.modified ? formatLastUpdatedDate(image.modified, image.modified) : "";
  // Minor chips are left out on small backdrops and titlecards
  const chips = [
    { label: image.width && image.height ? `${image.width} × ${image.height}` : "", minor: false },
    { label: image.extension ? image.extension.replace(/^\./, "").toUpperCase() : "", minor: true },
    { label: image.file_size ? formatDownloadSize(image.file_size) : "", minor: false },
    { label: image.language, minor: true },
  ].filter((chip) => chip.label);

  const copyURL = async () => {
    if (!image.original_url) return;
    try {
      await copyText(image.original_url);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      toast.error("Could not copy the image URL");
    }
  };

  return (
    <div
      className={cn(
        "@container flex flex-col text-white",
        !panel &&
          "absolute inset-0 justify-end overflow-hidden bg-gradient-to-t from-black/95 via-black/70 to-black/20 animate-in fade-in duration-200"
      )}
      onClick={stop}
      onDoubleClick={(e) => {
        e.stopPropagation();
        onClose();
      }}
    >
      {/* A panel closes by tapping outside it */}
      {!panel && (
        <button
          type="button"
          aria-label="Close image info"
          className="absolute top-1.5 right-1.5 z-10 flex size-6 cursor-pointer items-center justify-center rounded-full bg-black/50 text-white/80 ring-1 ring-white/15 backdrop-blur-sm transition-colors hover:bg-black/70 hover:text-white"
          onClick={onClose}
          onDoubleClick={stop}
        >
          <X className="size-3.5" />
        </button>
      )}

      <div
        className={cn(
          "flex flex-col",
          !panel && "animate-in slide-in-from-bottom-2 duration-300",
          panel ? "gap-2" : compact ? "gap-1 p-2" : "gap-1.5 p-2.5"
        )}
      >
        {/* Short images put the type and title on one line, clear of the close button */}
        {compact ? (
          <div className="flex min-w-0 items-baseline gap-1.5 pr-7 leading-tight">
            <span className="shrink-0 text-[10px] font-medium uppercase tracking-wider text-white/60">
              {imageTypeLabel(image)}
            </span>
            <span className="truncate text-xs font-semibold">{title}</span>
          </div>
        ) : (
          <div className="min-w-0">
            <div className="text-[10px] font-medium uppercase tracking-wider text-white/60">
              {imageTypeLabel(image)}
            </div>
            <div className="line-clamp-2 text-sm font-semibold leading-tight">{title}</div>
          </div>
        )}

        {chips.length > 0 && (
          <div className="flex flex-wrap gap-1">
            {chips.map((chip) => (
              <span
                key={chip.label}
                className={cn(
                  "rounded-full bg-white/10 px-1.5 py-0.5 text-[10px] leading-none font-medium tabular-nums ring-1 ring-white/15",
                  compact && chip.minor && "hidden @[240px]:inline-block"
                )}
              >
                {chip.label}
              </span>
            ))}
          </div>
        )}

        {/* Posters have room for the date on its own line, short images keep it beside the buttons */}
        <div className={cn("flex gap-2", compact ? "items-center justify-between" : "flex-col items-stretch")}>
          {modified && (
            <span
              className={cn("min-w-0 truncate text-[10px] text-white/60", compact && "hidden @[260px]:block")}
              title={formatDateAndTime(image.modified)}
            >
              Modified {modified.charAt(0).toLowerCase() + modified.slice(1)}
            </span>
          )}
          <div className={cn("flex shrink-0 items-center gap-1", compact && "ml-auto")}>
            {/* Copies the full quality image on MediUX */}
            {image.original_url && (
              <button
                type="button"
                aria-label="Copy full quality image URL"
                title={copied ? "Copied" : "Copy full quality image URL"}
                className="flex size-6 cursor-pointer items-center justify-center rounded-md bg-white/10 text-white/80 ring-1 ring-white/15 transition-colors hover:bg-white/20 hover:text-white"
                onClick={() => void copyURL()}
                onDoubleClick={stop}
              >
                {copied ? <Check className="size-3.5" /> : <Link2 className="size-3.5" />}
              </button>
            )}
            {onDownload && (
              <button
                type="button"
                aria-label="Download this image"
                title="Download this image to your media server"
                className={cn(
                  "flex h-6 cursor-pointer items-center justify-center gap-1 rounded-md bg-[var(--primary-dynamic)] px-2 text-[11px] font-semibold text-primary-foreground transition-colors hover:bg-[var(--primary-dynamic)]/90",
                  !compact && "flex-1"
                )}
                onClick={onDownload}
                onDoubleClick={stop}
              >
                <Download className="size-3.5" />
                <span className={cn(compact && "hidden @[200px]:inline")}>Download</span>
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
