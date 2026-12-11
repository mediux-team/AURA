# BEAM accent engine

BEAM (Background Extracted Accents and Mesh) is MediUX's colour engine. The MediUX owner allowed aura to use it.

`accent/` is `packages/beam/src/accent` from the private mediux-team/mediux.io repo, copied without changes (model `backdrop-accent-v4`, mediux.io commit `ad24e9131`). It's left out of prettier and eslint so it stays the same as MediUX's copy.

To update it, copy the folder again from mediux.io and change the commit above.

aura uses it in `src/helper/image-colors.ts`, the same way MediUX's site picks a page's colour from a backdrop.
