/**
 * Image utility functions for handling aspect ratios and sizing
 */
export type AspectRatio = "poster" | "backdrop" | "titlecard" | "album" | "logo";

/**
 * Returns the appropriate Tailwind class for a given aspect ratio
 */
export function getAspectRatioClass(aspect: AspectRatio): string {
  switch (aspect) {
    case "poster":
      return "aspect-[2/3]";
    case "backdrop":
    case "titlecard":
    case "logo":
      return "aspect-video";
    case "album":
      return "aspect-square";
    default:
      return "aspect-[2/3]";
  }
}

// Widths aura resizes /api/images to with ?w=, the browser picks one from srcSet
const RESIZED_WIDTHS = [256, 384, 640, 828, 1080];

// resizedImage is the image at width, for images aura serves. Other images stay as they are.
export function resizedImage(src: string, width: number): string {
  if (!src.startsWith("/api/images/")) return src;
  return `${src}${src.includes("?") ? "&" : "?"}w=${width}`;
}

// resizedSrcSet lists the image at each width, for images aura serves
export function resizedSrcSet(src: string, widths: number[] = RESIZED_WIDTHS): string | undefined {
  if (!src.startsWith("/api/images/")) return undefined;
  return widths.map((width) => `${resizedImage(src, width)} ${width}w`).join(", ");
}

/**
 * Returns the appropriate sizes attribute for image elements
 */
export function getImageSizes(type: string): string {
  return ["backdrop", "titlecard"].includes(type.toLowerCase()) ? "(max-width: 640px) 50vw, 300px" : "300px";
}
