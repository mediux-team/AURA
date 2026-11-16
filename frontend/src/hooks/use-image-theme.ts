import { applyImageColors, clearImageColors, extractImageColors } from "@/helper/image-colors";

import { useEffect } from "react";

// useImageTheme colours the app with the first of the images that has colour, while the page using it is open.
// The theme goes back to its own colours when the page closes.
export function useImageTheme(imageURLs: string[]) {
  const key = imageURLs.join("|");

  useEffect(() => {
    if (!key) return;
    let cancelled = false;
    (async () => {
      for (const url of key.split("|")) {
        const colors = await extractImageColors(url);
        if (cancelled) return;
        if (colors) {
          applyImageColors(colors);
          return;
        }
      }
      // None of the images has colour, so the theme's own colours are used
      clearImageColors();
    })();
    return () => {
      cancelled = true;
    };
  }, [key]);

  // Only when the page closes, so changing images doesn't flash the default colours
  useEffect(() => () => clearImageColors(), []);
}
