import { type ComponentType } from "react";
import { type RouteObject, redirect } from "react-router";

import { ErrorPage } from "@/vite/error-page";
import { RootLayout } from "@/vite/root-layout";

// page loads a page's code when it's opened
const page = (load: () => Promise<{ default: ComponentType }>) => async () => ({ Component: (await load()).default });

// Every page, one per folder in src/app
export const routes: RouteObject[] = [
  {
    path: "/",
    Component: RootLayout,
    ErrorBoundary: ErrorPage, // app/error.tsx
    children: [
      { index: true, lazy: page(() => import("@/app/page")) },
      { path: "app-loading", lazy: page(() => import("@/app/app-loading/page")) },
      { path: "change-log", lazy: page(() => import("@/app/change-log/page")) },
      { path: "collection-item", lazy: page(() => import("@/app/collection-item/page")) },
      { path: "collections", lazy: page(() => import("@/app/collections/page")) },
      { path: "creator/:username", lazy: page(() => import("@/app/creator/[username]/page")) },
      { path: "dashboard", lazy: page(() => import("@/app/dashboard/page")) },
      { path: "download-queue", lazy: page(() => import("@/app/download-queue/page")) },
      { path: "jobs", lazy: page(() => import("@/app/jobs/page")) },
      { path: "login", lazy: page(() => import("@/app/login/page")) },
      { path: "logs", lazy: page(() => import("@/app/logs/page")) },
      { path: "media-item", lazy: page(() => import("@/app/media-item/page")) },
      { path: "media-items", lazy: page(() => import("@/app/media-items/page")) },
      { path: "new-sets", lazy: page(() => import("@/app/new-sets/page")) },
      { path: "onboarding", lazy: page(() => import("@/app/onboarding/page")) },
      { path: "sandbox", lazy: page(() => import("@/app/sandbox/page")) },
      { path: "saved-items", lazy: page(() => import("@/app/saved-items/page")) },
      { path: "sets/:set-id", lazy: page(() => import("@/app/sets/[set-id]/page")) },
      { path: "settings", lazy: page(() => import("@/app/settings/page")) },
      { path: "statistics", lazy: page(() => import("@/app/statistics/page")) },

      // Old links
      { path: "user/:username", loader: ({ params }) => redirect(`/creator/${params.username}`) },
      { path: "saved-sets", loader: ({ request }) => redirect(`/saved-items${new URL(request.url).search}`) },

      { path: "*", lazy: page(() => import("@/app/not-found")) }, // app/not-found.tsx
    ],
  },
];
