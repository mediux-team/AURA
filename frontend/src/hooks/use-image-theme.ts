import { applyImageColors, clearImageColors, colorsFromHex, extractImageColors } from "@/helper/image-colors";

import { useEffect } from "react";

// Dev builds only: localStorage "themeSource" set to "small" skips BEAM's picks, "mediux" skips the images too,
// "default" skips MediUX's colour too
const devThemeSource = () => (import.meta.env.DEV ? localStorage.getItem("themeSource") : null);

// useImageTheme colours the app with the first image BEAM finds a colour in, else the first image's smaller colourful
// part, else fallbackColor, while the page using it is open. The theme goes back to its own colours when the page closes.
export function useImageTheme(imageURLs: string[], fallbackColor?: string) {
  const key = imageURLs.join("|");

  useEffect(() => {
    if (!key && !fallbackColor) return;
    let cancelled = false;
    (async () => {
      const source = devThemeSource();
      const skipImages = source === "mediux" || source === "default";
      const smalls = [];
      for (const url of key && !skipImages ? key.split("|") : []) {
        const colors = await extractImageColors(url);
        if (cancelled) return;
        if (colors.main && source !== "small") {
          applyImageColors(colors.main);
          return;
        }
        smalls.push(colors.small);
      }
      // BEAM found no colour, so the first image's smaller colourful part
      const small = smalls.find((colors) => colors !== null);
      if (small) {
        applyImageColors(small);
        return;
      }
      // None of the images has colour, so the fallback colour, else the theme's own colours are used
      const fallback = source === "default" ? null : colorsFromHex(fallbackColor);
      if (fallback) applyImageColors(fallback);
      else clearImageColors();
    })();
    return () => {
      cancelled = true;
    };
  }, [key, fallbackColor]);

  // Only when the page closes, so changing images doesn't flash the default colours
  useEffect(() => () => clearImageColors(), []);
}
