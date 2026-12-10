// The web UI build. aura embeds it and serves it with the API.
import tailwindcss from "@tailwindcss/postcss";
import react from "@vitejs/plugin-react";
import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { type Plugin, defineConfig } from "vite";

const here = (path: string) => fileURLToPath(new URL(path, import.meta.url));

// The version shown in the app, from VERSION.txt when it isn't set
if (!process.env.VITE_APP_VERSION) {
  try {
    process.env.VITE_APP_VERSION = readFileSync(here("../VERSION.txt"), "utf8").trim();
  } catch {
    process.env.VITE_APP_VERSION = "dev";
  }
}

// The built UI goes in the Go backend, which embeds it
const outDir = here("../backend/web/dist");

// Vite empties dist on each build, this puts back the file that keeps the folder in git
const keepDist = (): Plugin => ({
  name: "keep-dist",
  closeBundle() {
    writeFileSync(`${outDir}/.gitkeep`, "");
  },
});

export default defineConfig({
  plugins: [react(), keepDist()],
  resolve: {
    alias: { "@": here("src") },
  },
  css: {
    postcss: { plugins: [tailwindcss()] },
  },
  build: {
    outDir,
    emptyOutDir: true,
    rolldownOptions: {
      output: {
        // React rarely changes, so browsers keep it cached across aura updates
        codeSplitting: {
          groups: [{ name: "react", test: /node_modules[\\/](react|react-dom|scheduler|react-router)[\\/]/ }],
        },
      },
    },
  },
  server: {
    port: 3001,
    strictPort: true,
    // The API and its live events come from aura on 3000
    proxy: {
      "/api": "http://localhost:3000",
      "/swagger": "http://localhost:3000",
    },
  },
});
