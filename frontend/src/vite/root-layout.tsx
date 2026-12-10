import { LazyMotion } from "motion/react";
import { Toaster } from "sonner";

import { Outlet, ScrollRestoration } from "react-router";

import { ScrollMemory } from "@/vite/scroll-memory";

import AppFooter from "@/components/layout/app-footer";
import { Navbar } from "@/components/layout/app-navbar";
import { BackgroundTasks } from "@/components/layout/background-tasks";
import { FloatingButtons } from "@/components/layout/floating-buttons";
import { JumpToTop } from "@/components/shared/jump-to-top";
import { ViewDensityProvider } from "@/components/shared/view-density-context";

const APP_VERSION = import.meta.env.VITE_APP_VERSION || "dev";

// The animation engine loads on its own, after the first page shows
const loadMotionFeatures = () => import("@/vite/motion-features").then((m) => m.default);

// RootLayout is around every page, the page shows in <Outlet />. The <html> and <body> parts are in index.html.
export function RootLayout() {
  return (
    <LazyMotion features={loadMotionFeatures}>
      <ViewDensityProvider>
        {/* Navbar */}
        <Navbar version={APP_VERSION} />

        {/* Main Content */}
        <main className="flex-1">
          <Outlet />
        </main>
      </ViewDensityProvider>

      {/* Footer */}
      <AppFooter version={APP_VERSION} />
      {/* Toasts float at the bottom like the save status, just above it */}
      <Toaster theme="dark" position="bottom-center" offset={{ bottom: 72 }} mobileOffset={{ bottom: 72 }} />
      <BackgroundTasks />
      {/* Floating buttons, a page's Refresh button goes on the right of Jump to Top */}
      <FloatingButtons>
        <JumpToTop />
      </FloatingButtons>

      {/* A new page starts at the top, and Back returns to where you were */}
      <ScrollRestoration />
      <ScrollMemory />
    </LazyMotion>
  );
}
