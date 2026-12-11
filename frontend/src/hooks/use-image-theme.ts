import { applyImageColors, clearImageColors, colorsFromHex, extractImageColors } from "@/helper/image-colors";

import { useEffect } from "react";

// Dev builds only: localStorage "themeSource" set to "mediux" skips the images, "default" skips MediUX's colour too
const devThemeSource = () => (import.meta.env.DEV ? localStorage.getItem("themeSource") : null);

// useImageTheme colours the app with the first of the images that has colour, else fallbackColor, while the page
// using it is open. The theme goes back to its own colours when the page closes.
export function useImageTheme(imageURLs: string[], fallbackColor?: string) {
  const key = imageURLs.join("|");

  useEffect(() => {
    if (!key && !fallbackColor) return;
    let cancelled = false;
    (async () => {
      const source = devThemeSource();
      const skipImages = source === "mediux" || source === "default";
      for (const url of key && !skipImages ? key.split("|") : []) {
        const colors = await extractImageColors(url);
        if (cancelled) return;
        if (colors) {
          applyImageColors(colors);
          return;
        }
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
