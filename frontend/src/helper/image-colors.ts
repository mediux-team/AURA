// The colours of an image, for theming a page with it. MediUX will send these for its images later.
export interface ImageColors {
  vibrant: [number, number, number]; // The image's most colourful main colour, as RGB
  darkMuted: [number, number, number]; // Its dark, less colourful shade, as RGB
}

type RGB = [number, number, number];

// How small the image is drawn to read its colours, enough for the main ones and quick
const SAMPLE_WIDTH = 64;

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

// OKLCH keeps the same lightness across hues, unlike HSL where yellow looks much brighter than blue
const toLinear = (c: number) => {
  c /= 255;
  return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
};
const fromLinear = (c: number) => 255 * (c <= 0.0031308 ? c * 12.92 : 1.055 * c ** (1 / 2.4) - 0.055);

// rgbToOklch returns a colour's OKLCH lightness (0-1), chroma (how colourful it looks) and hue (in degrees)
const rgbToOklch = (rgb: RGB): [number, number, number] => {
  const [r, g, b] = rgb.map(toLinear);
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const lightness = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s;
  const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const bb = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return [lightness, Math.hypot(a, bb), ((Math.atan2(bb, a) * 180) / Math.PI + 360) % 360];
};

// oklchToLinear returns an OKLCH colour as linear RGB, outside 0-1 when the screen can't show it
const oklchToLinear = (lightness: number, chroma: number, hue: number): RGB => {
  const a = chroma * Math.cos((hue * Math.PI) / 180);
  const b = chroma * Math.sin((hue * Math.PI) / 180);
  const l = (lightness + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const m = (lightness - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const s = (lightness - 0.0894841775 * a - 1.291485548 * b) ** 3;
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ];
};

// vividColor is a hue at a lightness, with the given share of the most colour the screen can show for it
const vividColor = (lightness: number, hue: number, strength: number): RGB => {
  let low = 0;
  let high = 0.4;
  for (let i = 0; i < 20; i++) {
    const mid = (low + high) / 2;
    if (oklchToLinear(lightness, mid, hue).every((c) => c >= 0 && c <= 1)) low = mid;
    else high = mid;
  }
  return oklchToLinear(lightness, low * strength, hue).map((c) => fromLinear(Math.min(Math.max(c, 0), 1))) as RGB;
};

const loadImage = (url: string) =>
  new Promise<HTMLImageElement>((resolve, reject) => {
    const img = new Image();
    img.crossOrigin = "anonymous";
    img.onload = () => resolve(img);
    img.onerror = () => reject(new Error(`Couldn't load ${url}`));
    img.src = url;
  });

// extractImageColors reads an image's main colourful colour and its dark shade.
// It's null when the image can't be loaded or has no colour, like a black and white image.
export const extractImageColors = async (url: string): Promise<ImageColors | null> => {
  let img: HTMLImageElement;
  try {
    img = await loadImage(url);
  } catch {
    return null;
  }
  const width = SAMPLE_WIDTH;
  const height = Math.max(1, Math.round((img.naturalHeight / img.naturalWidth) * width));
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (!ctx) return null;
  ctx.drawImage(img, 0, 0, width, height);
  const { data } = ctx.getImageData(0, 0, width, height);

  // Colours by hue, each weighted by its chroma cubed, so a striking colour beats a larger dull one like skin
  const HUES = 24;
  const buckets = Array.from({ length: HUES }, () => ({ weight: 0, count: 0, r: 0, g: 0, b: 0 }));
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
    // Greys, near black and near white say little about the image's colour
    const [lightness, chroma, hue] = rgbToOklch(rgb);
    if (chroma < 0.04 || lightness < 0.25 || lightness > 0.95) continue;
    const weight = chroma ** 3;
    const bucket = buckets[Math.floor(hue / (360 / HUES)) % HUES];
    bucket.weight += weight;
    bucket.count++;
    bucket.r += rgb[0] * weight;
    bucket.g += rgb[1] * weight;
    bucket.b += rgb[2] * weight;
  }

  // A hue counts its neighbours too, so a colour split across two buckets isn't beaten by a smaller one.
  // It needs 1% of the image, so a few specks of colour don't win.
  const near = (i: number) => [buckets[(i + HUES - 1) % HUES], buckets[i], buckets[(i + 1) % HUES]];
  let best: (typeof buckets)[number] | null = null;
  let bestScore = 0;
  for (let i = 0; i < HUES; i++) {
    const [before, bucket, after] = near(i);
    if (before.count + bucket.count + after.count < (width * height) / 100) continue;
    const score = before.weight / 2 + bucket.weight + after.weight / 2;
    if (bucket.weight > 0 && score > bestScore) {
      best = bucket;
      bestScore = score;
    }
  }
  // Too little colour to theme with
  if (!best) return null;

  const vibrant: RGB = [best.r / best.weight, best.g / best.weight, best.b / best.weight];
  const darkMuted: RGB =
    dark.weight > 0 ? [dark.r / dark.weight, dark.g / dark.weight, dark.b / dark.weight] : [20, 20, 30];
  return { vibrant, darkMuted };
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

// applyImageColors themes the app with an image's colours. The main colour is the image's hue made about as
// colourful as the screen can show, at a lightness that keeps the dark text on primary buttons readable.
export const applyImageColors = (colors: ImageColors) => {
  const root = document.documentElement;
  const [h, s] = rgbToHsl(colors.vibrant);
  const saturation = Math.min(Math.max(s, 0.55), 0.9);
  const primary = vividColor(0.7, rgbToOklch(colors.vibrant)[2], 0.85 + 0.15 * s);
  const glow = hslToRgb([h, saturation * 0.8, 0.28]);
  const [mh, ms] = rgbToHsl(colors.darkMuted);
  const muted = hslToRgb([mh, Math.min(ms, 0.35), 0.16]);

  root.style.setProperty("--primary", css(primary));
  root.style.setProperty("--primary-dynamic", css(primary));
  root.style.setProperty("--ring", css(primary));
  root.style.setProperty("--dynamic-left", css(glow));
  root.style.setProperty("--dynamic-bottom", css(muted));
  root.style.setProperty("--dynamic-dark-muted", css(muted));
  root.style.setProperty("--logo-accent", css(primary));
};

// clearImageColors puts the theme back to its own colours
export const clearImageColors = () => {
  for (const variable of THEME_VARIABLES) document.documentElement.style.removeProperty(variable);
};
