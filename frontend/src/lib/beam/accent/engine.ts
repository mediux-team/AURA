/**
 * BEAM Backdrop accent model: artwork accent extraction for the Entity theme.
 *
 * This is the frozen production side of the Gradient Lab's Backdrop ranking
 * pipeline. Keep the constants and ordering here in sync with the frozen
 * model; the theme must never replace this with an average-colour picker.
 */

/** BEAM stamp of the frozen Backdrop accent model. */
export const BACKDROP_ACCENT_MODEL = "backdrop-accent-v4" as const;
export const FEATURE_VERSION = "oklab-ranking-v1" as const;
export const INPUT_VERSION = "rgba8-srgb-dual-u32-v1" as const;
export const ACCENT_BACKGROUND = "#000000" as const;
export const accentSurfaces = ["#000000", "#121212", "#242424"] as const;

export type HexColour = `#${string}`;
export type AccentSelection = "dominant" | "balanced";
export type AccentTarget = 4.5 | 7;
export type RgbaData = Uint8Array | Uint8ClampedArray;

export type PaletteEntry = {
  color: string;
  coverage: number;
};

export type ContrastCheck = {
  role: "accent-on-surface" | "button-text";
  foreground: string;
  background: string;
  ratio: number;
  target: AccentTarget;
  pass: true;
};

export type NormalisedAccent = {
  raw: string;
  color: string;
  rawContrast: number;
  contrast: number;
  blackContrast: number;
  surfaces: string[];
  checks: ContrastCheck[];
  target: AccentTarget;
  adjusted: boolean;
  background: string;
  onAccent: "#000000";
  lightnessChange: number;
};

export type AccentOptions = {
  count?: number;
  selection?: AccentSelection;
  mutedRescue?: boolean;
  target?: AccentTarget;
  surfaces?: readonly string[];
  unavailableReason?: string;
};

export type AccentAnalysis = {
  version: 2;
  input: {
    version: typeof INPUT_VERSION;
    width: number;
    height: number;
    pixelFormat: "rgba8-srgb";
    fingerprint: string;
  } | null;
  status: "image-derived" | "fallback";
  fallbackReason: string | null;
  palette: PaletteEntry[];
  selectionDecision: SelectionDecision;
  accent: NormalisedAccent;
  coverage: number;
  confidence: {
    dominantCoverage: number;
    gap: number;
    mixed: boolean;
  };
  options: {
    count: number;
    selection: AccentSelection;
    mutedRescue: boolean;
    target: AccentTarget;
    surfaces: string[];
  };
  verified: boolean;
};

export type RankingFeatures = {
  sqrtCoverage: number;
  accessibleChroma: number;
  colourCorrection: number;
  neutralCorrection: number;
};

export type SelectionDecision = {
  method:
    | "preference-ranking"
    | "fallback"
    | "dominant"
    | "balanced"
    | "muted-rescue";
  model?: typeof BACKDROP_ACCENT_MODEL;
  reason: string;
  previousColor: string | null;
  previousCoverage: number;
  selectedColor: string | null;
  selectedCoverage: number;
  ranking?: Array<PaletteEntry & { features: RankingFeatures; score: number }>;
};

export const backdropAccentModel = Object.freeze({
  version: BACKDROP_ACCENT_MODEL,
  minimumCoverage: 0.01,
  neutralChromaScale: 0.03,
  weights: Object.freeze({
    sqrtCoverage: 6.470092708941482,
    accessibleChroma: 17.519398080716876,
    colourCorrection: 0.6774530171200555,
    neutralCorrection: -4.727071826021211,
  }),
  baselineVotesSha256:
    "5d6ca96038e9799d4752c1013a5a36e2dc33df650021ca117ae6440b4535d103",
  trainingEntities: 803,
});

const validHex = (value: unknown): value is string =>
  typeof value === "string" && /^#[\da-f]{6}$/i.test(value);
const distance = (a: readonly number[], b: readonly number[]) =>
  a.reduce((sum, value, index) => sum + (value - (b[index] ?? 0)) ** 2, 0);

const clamp = (value: number, lo = 0, hi = 1) =>
  Math.max(lo, Math.min(hi, value));
const linear = (value: number) =>
  value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
const gamma = (value: number) =>
  value <= 0.0031308 ? 12.92 * value : 1.055 * value ** (1 / 2.4) - 0.055;

export function fromHex(value: string): number[] {
  return [1, 3, 5].map((index) => parseInt(value.slice(index, index + 2), 16));
}

export function rgbToLab(rgb: readonly number[]): [number, number, number] {
  const [r = 0, g = 0, b = 0] = rgb.map((value) => linear(value / 255));
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return [
    0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
    1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
    0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s,
  ];
}

export function labToRgb(values: readonly number[]): number[] {
  const [L = 0, a = 0, b = 0] = values;
  const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3;
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ].map((value) => 255 * clamp(gamma(value)));
}

export function hex(rgb: readonly number[]): string {
  return `#${rgb
    .map((value) =>
      Math.round(clamp(value, 0, 255))
        .toString(16)
        .padStart(2, "0"),
    )
    .join("")}`;
}

export function luminance(rgb: readonly number[]): number {
  const [r = 0, g = 0, b = 0] = rgb.map((value) => linear(clamp(value / 255)));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrastRatio(
  foreground: string,
  background: string = ACCENT_BACKGROUND,
): number {
  if (!validHex(foreground) || !validHex(background))
    throw new Error("Contrast requires six-digit sRGB hex colours.");
  const a = luminance(fromHex(foreground));
  const b = luminance(fromHex(background));
  return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
}

const inGamut = (values: readonly number[]) => {
  const [L = 0, a = 0, b = 0] = values;
  const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3;
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ].every((value) => value >= -1e-4 && value <= 1.0001);
};

export function fitGamut(lab: readonly number[]): number[] {
  if (inGamut(lab)) return [...lab];
  let lo = 0;
  let hi = 1;
  for (let i = 0; i < 8; i += 1) {
    const mid = (lo + hi) / 2;
    if (inGamut([lab[0] ?? 0, (lab[1] ?? 0) * mid, (lab[2] ?? 0) * mid]))
      lo = mid;
    else hi = mid;
  }
  return [lab[0] ?? 0, (lab[1] ?? 0) * lo, (lab[2] ?? 0) * lo];
}

/** Extract the lab's bounded, alpha-weighted dominant palette exactly. */
export function dominantPalette(
  data: RgbaData,
  width: number,
  height: number,
  count = 5,
): PaletteEntry[] {
  if (
    !Number.isInteger(width) ||
    !Number.isInteger(height) ||
    width < 1 ||
    height < 1 ||
    !(data instanceof Uint8Array || data instanceof Uint8ClampedArray) ||
    data.length !== width * height * 4
  )
    throw new Error("Invalid RGBA image.");
  if (!Number.isInteger(count) || count < 3 || count > 8)
    throw new Error("Choose 3–8 palette clusters.");

  const bins = new Map<
    number,
    { weight: number; rgb: [number, number, number] }
  >();
  for (let i = 0; i < data.length; i += 4) {
    const weight = (data[i + 3] ?? 0) / 255;
    if (weight < 0.05) continue;
    const key =
      (((data[i] ?? 0) >> 4) << 8) |
      (((data[i + 1] ?? 0) >> 4) << 4) |
      ((data[i + 2] ?? 0) >> 4);
    const bin = bins.get(key) ?? { weight: 0, rgb: [0, 0, 0] };
    bin.weight += weight;
    bin.rgb[0] += (data[i] ?? 0) * weight;
    bin.rgb[1] += (data[i + 1] ?? 0) * weight;
    bin.rgb[2] += (data[i + 2] ?? 0) * weight;
    bins.set(key, bin);
  }
  const samples = [...bins.values()]
    .map(({ rgb, weight }) => ({
      weight,
      lab: rgbToLab(rgb.map((value) => value / weight)),
    }))
    .sort((a, b) => b.weight - a.weight);
  if (!samples.length) return [];
  const total = samples.reduce((sum, point) => sum + point.weight, 0);
  const centres: number[][] = [samples[0]?.lab ?? [0, 0, 0]];
  while (centres.length < Math.min(count, samples.length)) {
    let best: number[] | undefined;
    let score = 0;
    for (const point of samples) {
      const d = Math.min(
        ...centres.map((centre) => distance(centre, point.lab)),
      );
      const value = d * Math.sqrt(point.weight / total);
      if (value > score && d > 0.0004) {
        best = point.lab;
        score = value;
      }
    }
    if (!best) break;
    centres.push(best);
  }

  let clusters: Array<{ weight: number; lab: number[] }> = [];
  for (let iteration = 0; iteration < 16; iteration += 1) {
    clusters = centres.map(() => ({ weight: 0, lab: [0, 0, 0] }));
    for (const point of samples) {
      let nearest = 0;
      centres.forEach((centre, index) => {
        if (
          distance(centre, point.lab) <
          distance(centres[nearest] ?? centre, point.lab)
        )
          nearest = index;
      });
      const cluster = clusters[nearest];
      if (!cluster) continue;
      cluster.weight += point.weight;
      for (let channel = 0; channel < 3; channel += 1)
        cluster.lab[channel] =
          (cluster.lab[channel] ?? 0) +
          (point.lab[channel] ?? 0) * point.weight;
    }
    clusters.forEach((point, index) => {
      if (point.weight)
        centres[index] = point.lab.map((value) => value / point.weight);
    });
  }

  const merged: Array<{ weight: number; lab: number[] }> = [];
  clusters.forEach((point, index) => {
    if (!point.weight) return;
    const lab = centres[index] ?? point.lab;
    const twin = merged.find((other) => distance(other.lab, lab) < 0.0036);
    if (twin) {
      twin.lab = twin.lab.map(
        (value, channel) =>
          (value * twin.weight + (lab[channel] ?? 0) * point.weight) /
          (twin.weight + point.weight),
      );
      twin.weight += point.weight;
    } else merged.push({ weight: point.weight, lab: [...lab] });
  });
  return merged
    .sort((a, b) => b.weight - a.weight)
    .map((point) => ({
      color: hex(labToRgb(fitGamut(point.lab))),
      coverage: point.weight / total,
    }));
}

export function normaliseAccent(
  raw: string,
  target: AccentTarget = 4.5,
  background: string | readonly string[] = ACCENT_BACKGROUND,
): NormalisedAccent {
  if (!validHex(raw)) throw new Error("Expected a six-digit hex colour.");
  if (![4.5, 7].includes(target))
    throw new Error("Choose the AA (4.5) or AAA (7) text target.");
  const supplied = Array.isArray(background) ? [...background] : [background];
  if (!supplied.length || supplied.some((colour) => !validHex(colour)))
    throw new Error("Provide valid dark surface colours.");
  const surfaces = [
    ...new Set([
      ACCENT_BACKGROUND,
      ...supplied.map((colour) => colour.toLowerCase()),
    ]),
  ];
  if (surfaces.some((colour) => contrastRatio("#ffffff", colour) < target))
    throw new Error(
      "The configured surfaces cannot share a light accent at this target. Use darker surfaces.",
    );
  const contrastBackground = surfaces.reduce((a, b) =>
    luminance(fromHex(a)) > luminance(fromHex(b)) ? a : b,
  );
  const normalisedRaw = raw.toLowerCase();
  const rawContrast = Math.min(
    ...surfaces.map((surface) => contrastRatio(normalisedRaw, surface)),
  );
  const passes = (colour: string) =>
    surfaces.every((surface) => contrastRatio(colour, surface) >= target) &&
    contrastRatio("#000000", colour) >= target;
  let colour = normalisedRaw;
  if (!passes(normalisedRaw)) {
    const [L, a, b] = rgbToLab(fromHex(normalisedRaw));
    const neutral = Math.hypot(a, b) < 1e-6;
    let low = L;
    let high = 1;
    colour = "#ffffff";
    for (let i = 0; i < 28; i += 1) {
      const mid = (low + high) / 2;
      const rgb = labToRgb(fitGamut([mid, a, b]));
      const candidate = hex(
        neutral ? [rgb[0] ?? 0, rgb[0] ?? 0, rgb[0] ?? 0] : rgb,
      );
      if (passes(candidate)) {
        high = mid;
        colour = candidate;
      } else low = mid;
    }
  }
  if (!passes(colour)) throw new Error("Accent contrast postcondition failed.");
  const checks: ContrastCheck[] = surfaces.map((surface) => ({
    role: "accent-on-surface",
    foreground: colour,
    background: surface,
    ratio: contrastRatio(colour, surface),
    target,
    pass: true,
  }));
  checks.push({
    role: "button-text",
    foreground: "#000000",
    background: colour,
    ratio: contrastRatio("#000000", colour),
    target,
    pass: true,
  });
  return {
    raw: normalisedRaw,
    color: colour,
    rawContrast,
    contrast: contrastRatio(colour, contrastBackground),
    blackContrast: contrastRatio(colour),
    surfaces,
    checks,
    target,
    adjusted: colour !== normalisedRaw,
    background: contrastBackground,
    onAccent: "#000000",
    lightnessChange:
      rgbToLab(fromHex(colour))[0] - rgbToLab(fromHex(normalisedRaw))[0],
  };
}

export function accentRankingFeatures(
  raw: string,
  accessible: string,
  coverage: number,
): RankingFeatures {
  const before = rgbToLab(fromHex(raw));
  const after = rgbToLab(fromHex(accessible));
  const chroma = Math.hypot(after[1], after[2]);
  const correction = Math.hypot(
    ...after.map((value, index) => value - (before[index] ?? 0)),
  );
  return {
    sqrtCoverage: Math.sqrt(coverage),
    accessibleChroma: chroma,
    colourCorrection: correction,
    neutralCorrection:
      correction * Math.exp(-chroma / backdropAccentModel.neutralChromaScale),
  };
}

export function accentRankingScore(
  features: RankingFeatures,
  selection: AccentSelection = "dominant",
): number {
  return Object.entries(backdropAccentModel.weights).reduce(
    (sum, [name, weight]) =>
      sum +
      features[name as keyof RankingFeatures] *
        weight *
        (name === "accessibleChroma" && selection === "balanced" ? 1.15 : 1),
    0,
  );
}

export function selectAccentCandidate(
  palette: readonly PaletteEntry[],
  selection: AccentSelection = "dominant",
  mutedRescue = true,
  options: { target?: AccentTarget; surfaces?: readonly string[] } = {},
): { candidate: PaletteEntry | undefined; decision: SelectionDecision } {
  const legacyCandidate = palette[0];
  const legacyDecision: SelectionDecision = {
    method: selection,
    reason:
      selection === "balanced"
        ? "Coverage and chroma balance"
        : "Largest image colour cluster",
    previousColor: legacyCandidate?.color ?? null,
    previousCoverage: legacyCandidate?.coverage ?? 0,
    selectedColor: legacyCandidate?.color ?? null,
    selectedCoverage: legacyCandidate?.coverage ?? 0,
  };
  if (!mutedRescue || !palette.length)
    return { candidate: legacyCandidate, decision: legacyDecision };
  const target = options.target ?? 4.5;
  const surfaces = options.surfaces ?? accentSurfaces;
  const eligible = palette.filter(
    (candidate) => candidate.coverage >= backdropAccentModel.minimumCoverage,
  );
  const fallbackCandidate = palette[0];
  const candidates = eligible.length
    ? eligible
    : fallbackCandidate
      ? [fallbackCandidate]
      : [];
  const scored = candidates.map((candidate) => {
    const accessible = normaliseAccent(candidate.color, target, surfaces);
    const features = accentRankingFeatures(
      candidate.color,
      accessible.color,
      candidate.coverage,
    );
    return {
      candidate,
      features,
      score: accentRankingScore(features, selection),
    };
  });
  const winner = scored.reduce((best, current) =>
    current.score > best.score ? current : best,
  );
  return {
    candidate: winner.candidate,
    decision: {
      method: "preference-ranking",
      model: BACKDROP_ACCENT_MODEL,
      reason:
        "Image coverage and colourfulness, with a penalty for lightened neutral shadows",
      previousColor: legacyCandidate?.color ?? null,
      previousCoverage: legacyCandidate?.coverage ?? 0,
      selectedColor: winner.candidate.color,
      selectedCoverage: winner.candidate.coverage,
      ranking: scored.map(({ candidate, features, score }) => ({
        ...candidate,
        features,
        score,
      })),
    },
  };
}

export function sampleFingerprint(
  data: RgbaData,
  width: number,
  height: number,
): string {
  let a = 0x811c9dc5;
  let b = 0x9e3779b9;
  for (const value of data) {
    a = Math.imul(a ^ value, 0x01000193) >>> 0;
    b = Math.imul(b ^ value, 0x85ebca6b) >>> 0;
  }
  return `${width}x${height}-${a.toString(16).padStart(8, "0")}${b.toString(16).padStart(8, "0")}`;
}

export function extractAccessibleAccent(
  data: RgbaData | null | undefined,
  width: number,
  height: number,
  options: AccentOptions = {},
): AccentAnalysis {
  const {
    count = 5,
    selection = "dominant",
    mutedRescue = true,
    target = 4.5,
    surfaces = accentSurfaces,
  } = options;
  if (!["dominant", "balanced"].includes(selection))
    throw new Error("Unknown accent selection strategy.");
  if (!Number.isInteger(count) || count < 3 || count > 8)
    throw new Error("Choose 3–8 palette clusters.");
  if (typeof mutedRescue !== "boolean")
    throw new Error("Muted accent rescue must be a boolean.");
  const fallback = normaliseAccent("#9ca3af", target, surfaces);
  let palette: PaletteEntry[] = [];
  let reason = options.unavailableReason ?? null;
  if (!reason) {
    try {
      if (!data) throw new Error("Image data is required.");
      palette = dominantPalette(data, width, height, count);
      if (!palette.length) reason = "no-visible-pixels";
    } catch {
      reason = "invalid-image-data";
    }
  }
  const { candidate, decision } = selectAccentCandidate(
    palette,
    selection,
    mutedRescue,
    {
      target,
      surfaces,
    },
  );
  const accent = candidate
    ? normaliseAccent(candidate.color, target, surfaces)
    : fallback;
  const coverage = candidate?.coverage ?? 0;
  return {
    version: 2,
    input: candidate
      ? {
          version: INPUT_VERSION,
          width,
          height,
          pixelFormat: "rgba8-srgb",
          fingerprint: data ? sampleFingerprint(data, width, height) : "",
        }
      : null,
    status: candidate ? "image-derived" : "fallback",
    fallbackReason: reason,
    palette,
    selectionDecision: candidate
      ? decision
      : {
          ...decision,
          method: "fallback",
          reason: reason ?? "No usable image pixels",
        },
    accent,
    coverage,
    confidence: {
      dominantCoverage: palette[0]?.coverage ?? 0,
      gap: (palette[0]?.coverage ?? 0) - (palette[1]?.coverage ?? 0),
      mixed:
        palette.length > 1 &&
        (palette[0]?.coverage ?? 0) - (palette[1]?.coverage ?? 0) < 0.05,
    },
    options: {
      count,
      selection,
      mutedRescue,
      target,
      surfaces: accent.surfaces,
    },
    verified: accent.checks.every((check) => check.pass),
  };
}
