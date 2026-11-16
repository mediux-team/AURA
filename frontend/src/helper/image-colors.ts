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

  // Colours by hue, each weighted by how colourful it is, so the largest colourful area wins
  const HUES = 24;
  const buckets = Array.from({ length: HUES }, () => ({ weight: 0, r: 0, g: 0, b: 0 }));
  const dark = { weight: 0, r: 0, g: 0, b: 0 };
  for (let i = 0; i < data.length; i += 4) {
    if (data[i + 3] < 128) continue;
    const rgb: RGB = [data[i], data[i + 1], data[i + 2]];
    const [h, s, l] = rgbToHsl(rgb);
    if (l < 0.35 && l > 0.04) {
      dark.weight++;
      dark.r += rgb[0];
      dark.g += rgb[1];
      dark.b += rgb[2];
    }
    // Greys, near black and near white say little about the image's colour
    if (s < 0.25 || l < 0.15 || l > 0.9) continue;
    const weight = s * (1 - Math.abs(l - 0.5));
    const bucket = buckets[Math.floor(h * HUES) % HUES];
    bucket.weight += weight;
    bucket.r += rgb[0] * weight;
    bucket.g += rgb[1] * weight;
    bucket.b += rgb[2] * weight;
  }

  const best = buckets.reduce((a, b) => (b.weight > a.weight ? b : a));
  // Too little colour to theme with
  if (best.weight < (width * height) / 50) return null;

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

// applyImageColors themes the app with an image's colours. The colour is made light enough for the dark text on
// primary buttons.
export const applyImageColors = (colors: ImageColors) => {
  const root = document.documentElement;
  const [h, s] = rgbToHsl(colors.vibrant);
  const saturation = Math.min(Math.max(s, 0.55), 0.9);
  const primary = hslToRgb([h, saturation, 0.66]);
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
