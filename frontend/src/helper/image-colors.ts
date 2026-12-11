import {
  extractAccessibleAccent,
  fromHex,
  normaliseAccent,
  selectAccentCandidate,
  vibrantAccent,
} from "@/lib/beam/accent/index.ts";

// The colours to theme a page with: a source colour, from an image or MediUX, and a dark shade
export interface ImageColors {
  accent: string; // The source colour as #rrggbb, made readable before it's used
  darkMuted: [number, number, number]; // A dark, less colourful shade, as RGB
}

type RGB = [number, number, number];

// MediUX's page surfaces, the primary is made readable on the lightest
const SURFACES = ["#000000", "#0e0e0e", "#1e1e1e"];
const TARGET = 4.5;

// Images are read at most this many pixels across, like MediUX does
const SAMPLE_SIZE = 96;

const rgbToHsl = ([r, g, b]: RGB): [number, number, number] => {
  r /= 255;
  g /= 255;
  b /= 255;
  const max = Math.max(r, g, b);
  const min = Math.min(r, g, b);
  const l = (max + min) / 2;
  if (max === min) return [0, 0, l];
  const d = max - min;
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
  let h = max === r ? (g - b) / d + (g < b ? 6 : 0) : max === g ? (b - r) / d + 2 : (r - g) / d + 4;
  h /= 6;
  return [h, s, l];
};

const hslToRgb = ([h, s, l]: [number, number, number]): RGB => {
  if (s === 0) return [l * 255, l * 255, l * 255];
  const hue = (p: number, q: number, t: number) => {
    if (t < 0) t += 1;
    if (t > 1) t -= 1;
    if (t < 1 / 6) return p + (q - p) * 6 * t;
    if (t < 1 / 2) return q;
    if (t < 2 / 3) return p + (q - p) * (2 / 3 - t) * 6;
    return p;
  };
  const q = l < 0.5 ? l * (1 + s) : l + s - l * s;
  const p = 2 * l - q;
  return [hue(p, q, h + 1 / 3) * 255, hue(p, q, h) * 255, hue(p, q, h - 1 / 3) * 255];
};

// OKLCH chroma, how colourful a colour looks
const toLinear = (c: number) => {
  c /= 255;
  return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
};
const oklchChroma = (rgb: RGB) => {
  const [r, g, b] = rgb.map(toLinear);
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const bb = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return Math.hypot(a, bb);
};

// A grey says nothing about the image, so the next colour is used instead. Muted colours like taupe still count.
const isGrey = (hex: string) => oklchChroma(fromHex(hex) as RGB) < 0.03;

const loadImage = (url: string) =>
  new Promise<HTMLImageElement>((resolve, reject) => {
    const img = new Image();
    img.crossOrigin = "anonymous";
    img.onload = () => resolve(img);
    img.onerror = () => reject(new Error(`Couldn't load ${url}`));
    img.src = url;
  });

// A small colour has to cover this share of the image, so a speck of colour isn't used
const SMALL_COLOR_COVERAGE = 0.05;

// An image's colours: BEAM's pick, and a smaller colourful part for when BEAM's pick is grey. Each is null without one.
export interface ImageColorChoices {
  main: ImageColors | null;
  small: ImageColors | null;
}

const NO_COLORS: ImageColorChoices = { main: null, small: null };

// extractImageColors picks an image's colour with MediUX's BEAM, the same way MediUX colours a page from a backdrop.
// small is the biggest of the image's colourful parts, for when BEAM's pick is grey, like a mostly black poster.
export const extractImageColors = async (url: string): Promise<ImageColorChoices> => {
  let img: HTMLImageElement;
  try {
    img = await loadImage(url);
  } catch {
    return NO_COLORS;
  }
  const scale = Math.min(1, SAMPLE_SIZE / Math.max(img.naturalWidth, img.naturalHeight));
  const width = Math.max(1, Math.round(img.naturalWidth * scale));
  const height = Math.max(1, Math.round(img.naturalHeight * scale));
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (!ctx) return NO_COLORS;
  ctx.drawImage(img, 0, 0, width, height);
  const { data } = ctx.getImageData(0, 0, width, height);

  const analysis = extractAccessibleAccent(data, width, height, {
    count: 5,
    selection: "dominant",
    mutedRescue: true,
    target: TARGET,
  });
  if (analysis.status !== "image-derived" || !analysis.verified || analysis.palette.length === 0) return NO_COLORS;
  const { candidate } = selectAccentCandidate(analysis.palette, analysis.options.selection, true, {
    target: TARGET,
    surfaces: SURFACES,
  });
  const main = candidate && !isGrey(candidate.color) ? candidate.color : null;
  // BEAM's palette is sorted biggest first
  const small =
    analysis.palette.find((entry) => entry.coverage >= SMALL_COLOR_COVERAGE && !isGrey(entry.color))?.color ?? null;
  if (!main && !small) return NO_COLORS;

  // The image's dark colours, for the page's dark tint
  const dark = { weight: 0, r: 0, g: 0, b: 0 };
  for (let i = 0; i < data.length; i += 4) {
    if (data[i + 3] < 128) continue;
    const rgb: RGB = [data[i], data[i + 1], data[i + 2]];
    const [, , l] = rgbToHsl(rgb);
    if (l < 0.35 && l > 0.04) {
      dark.weight++;
      dark.r += rgb[0];
      dark.g += rgb[1];
      dark.b += rgb[2];
    }
  }
  const darkMuted: RGB =
    dark.weight > 0 ? [dark.r / dark.weight, dark.g / dark.weight, dark.b / dark.weight] : [20, 20, 30];
  const colors = (accent: string | null) => (accent ? { accent: accent.toLowerCase(), darkMuted } : null);
  return { main: colors(main), small: colors(small) };
};

// colorsFromHex themes with one colour, like MediUX's accent for an item. It's null for a grey, like an image with no colour.
export const colorsFromHex = (hex: string | undefined): ImageColors | null => {
  if (!hex || !/^#[0-9a-f]{6}$/i.test(hex) || isGrey(hex)) return null;
  return { accent: hex.toLowerCase(), darkMuted: fromHex(hex) as RGB };
};

// mediuxPrimary is the page's main colour from a source colour, made like MediUX's: readable on its surfaces,
// a little more vivid, then readable again, so the dark text on primary buttons stays readable too
const mediuxPrimary = (source: string) => {
  const legible = normaliseAccent(source, TARGET, SURFACES[2]).color;
  return normaliseAccent(vibrantAccent(legible), TARGET, SURFACES[2]).color;
};

const css = ([r, g, b]: RGB) => `rgb(${Math.round(r)} ${Math.round(g)} ${Math.round(b)})`;

// The theme variables the colours change, put back to the defaults when they're cleared
const THEME_VARIABLES = [
  "--primary",
  "--primary-dynamic",
  "--ring",
  "--dynamic-left",
  "--dynamic-bottom",
  "--dynamic-dark-muted",
  "--logo-accent",
] as const;

// applyImageColors themes the app with the colours, the glow and dark tint following the main colour's hue
export const applyImageColors = (colors: ImageColors) => {
  const root = document.documentElement;
  const primary = mediuxPrimary(colors.accent);
  const [h, s] = rgbToHsl(fromHex(primary) as RGB);
  const glow = hslToRgb([h, Math.min(Math.max(s, 0.55), 0.9) * 0.8, 0.28]);
  const [mh, ms] = rgbToHsl(colors.darkMuted);
  const muted = hslToRgb([mh, Math.min(ms, 0.35), 0.16]);

  root.style.setProperty("--primary", primary);
  root.style.setProperty("--primary-dynamic", primary);
  root.style.setProperty("--ring", primary);
  root.style.setProperty("--dynamic-left", css(glow));
  root.style.setProperty("--dynamic-bottom", css(muted));
  root.style.setProperty("--dynamic-dark-muted", css(muted));
  root.style.setProperty("--logo-accent", primary);
};

// clearImageColors puts the theme back to its own colours
export const clearImageColors = () => {
  for (const variable of THEME_VARIABLES) document.documentElement.style.removeProperty(variable);
};
