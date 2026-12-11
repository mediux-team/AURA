import { fitGamut, fromHex, hex, labToRgb, rgbToLab } from "./engine.ts";

/** Share of the gap to the gamut's most saturated chroma that vibrance closes. */
const VIBRANCE = 0.4;
/** Below this OKLCH chroma the hue is noise, so greys stay grey. */
const ACHROMATIC_CHROMA = 0.006;

/**
 * Vibrance in OKLCH: keep lightness and hue, and move chroma 40% of the way to
 * the most saturated in-gamut chroma at that lightness and hue. Muted accents
 * gain most; already vivid ones barely change.
 */
export function vibrantAccent(colour: string): string {
  const [l, a, b] = rgbToLab(fromHex(colour));
  const chroma = Math.hypot(a, b);
  if (chroma < ACHROMATIC_CHROMA) return colour.toLowerCase();
  const hue = Math.atan2(b, a);
  const [, maxA = 0, maxB = 0] = fitGamut([
    l,
    0.5 * Math.cos(hue),
    0.5 * Math.sin(hue),
  ]);
  const vivid = chroma + (Math.hypot(maxA, maxB) - chroma) * VIBRANCE;
  return hex(
    labToRgb(fitGamut([l, vivid * Math.cos(hue), vivid * Math.sin(hue)])),
  );
}

/** Share of the primary in the accent-tinted muted text colour. */
const mutedAccentPrimaryShare = 0.4;
/** Opacity of the white the primary is mixed with. */
const mutedAccentWhiteAlpha = 0.66;

/**
 * Muted text tinted with an accent: the accent mixed into a translucent white
 * in OKLab with premultiplied alpha (CSS `color-mix(in oklab, accent 40%,
 * rgb(255 255 255 / 0.66))`), precomputed so pages ship a concrete colour. A
 * white accent yields a neutral translucent white.
 */
export function mutedAccentColour(primary: string): string {
  const neutral = `rgb(255 255 255 / ${Math.round((mutedAccentPrimaryShare + (1 - mutedAccentPrimaryShare) * mutedAccentWhiteAlpha) * 1000) / 1000})`;
  if (!/^#[0-9a-f]{6}$/i.test(primary)) return neutral;
  const share = mutedAccentPrimaryShare;
  const whiteWeight = (1 - share) * mutedAccentWhiteAlpha;
  const alpha = share + whiteWeight;
  const primaryLab = rgbToLab(fromHex(primary));
  const whiteLab = [1, 0, 0];
  const lab = primaryLab.map(
    (value, index) =>
      (share * value + whiteWeight * (whiteLab[index] ?? 0)) / alpha,
  );
  const [r = 0, g = 0, b = 0] = labToRgb(lab).map((value) => Math.round(value));
  return `rgb(${r} ${g} ${b} / ${Math.round(alpha * 1000) / 1000})`;
}
