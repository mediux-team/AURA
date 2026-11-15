export interface ImageTypeLabelInput {
  image_type: string;
  season_number?: number | null;
  episode_number?: number | null;
}

// Formats an image's type/season/episode into a short human-readable label,
// e.g. "Poster", "Backdrop", "Season 01 Poster", "S01E03 Titlecard".
export const formatImageTypeLabel = (image: ImageTypeLabelInput): string => {
  const season =
    image.season_number !== undefined && image.season_number !== null
      ? String(image.season_number).padStart(2, "0")
      : undefined;
  const episode =
    image.episode_number !== undefined && image.episode_number !== null
      ? String(image.episode_number).padStart(2, "0")
      : undefined;

  switch (image.image_type) {
    case "poster":
      return "Poster";
    case "backdrop":
      return "Backdrop";
    case "season_poster":
      return `Season ${season ?? "??"} Poster`;
    case "titlecard":
      return `S${season ?? "??"}E${episode ?? "??"} Titlecard`;
    case "collection_poster":
      return "Collection Poster";
    case "collection_backdrop":
      return "Collection Backdrop";
    default:
      return "";
  }
};

const pad = (n: number) => String(n).padStart(2, "0");

// runs splits sorted numbers into runs that follow on, like 1-3, 5, 7-9
const runs = (numbers: number[]) => {
  const result: [number, number][] = [];
  for (const n of [...new Set(numbers)].sort((a, b) => a - b)) {
    const last = result[result.length - 1];
    if (last && n === last[1] + 1) last[1] = n;
    else result.push([n, n]);
  }
  return result;
};

// formatImageTypeLabels labels the images with runs of seasons and episodes shortened,
// e.g. "Poster", "Season 01–03 Posters", "S01 E01–E09 Titlecards"
export const formatImageTypeLabels = (images: ImageTypeLabelInput[]): string[] => {
  const labels: string[] = [];
  const seasonPosters: number[] = [];
  const titlecards = new Map<number, number[]>(); // Episodes by season

  for (const image of images) {
    if (image.image_type === "season_poster" && image.season_number != null && image.season_number > 0) {
      seasonPosters.push(image.season_number);
    } else if (image.image_type === "titlecard" && image.season_number != null && image.episode_number != null) {
      titlecards.set(image.season_number, [...(titlecards.get(image.season_number) ?? []), image.episode_number]);
    } else {
      const label = formatImageTypeLabel(image);
      if (label && !labels.includes(label)) labels.push(label);
    }
  }

  for (const [first, last] of runs(seasonPosters)) {
    labels.push(first === last ? `Season ${pad(first)} Poster` : `Season ${pad(first)}–${pad(last)} Posters`);
  }
  for (const season of [...titlecards.keys()].sort((a, b) => a - b)) {
    for (const [first, last] of runs(titlecards.get(season)!)) {
      labels.push(
        first === last
          ? `S${pad(season)} E${pad(first)} Titlecard`
          : `S${pad(season)} E${pad(first)}–E${pad(last)} Titlecards`
      );
    }
  }
  return labels;
};
