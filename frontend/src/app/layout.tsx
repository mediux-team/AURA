"use client";

import { Toaster } from "sonner";

import AppFooter from "@/components/layout/app-footer";
import { Navbar } from "@/components/layout/app-navbar";
import { BackgroundTasks } from "@/components/layout/background-tasks";
import { FloatingButtons } from "@/components/layout/floating-buttons";
import { JumpToTop } from "@/components/shared/jump-to-top";
import { ViewDensityProvider } from "@/components/shared/view-density-context";

import { gabarito } from "../../public/fonts/Gabarito";
import "./globals.css";

const APP_VERSION = process.env.NEXT_PUBLIC_APP_VERSION || "dev";

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <head>
        <link rel="manifest" href="/site.webmanifest" />
        <link rel="apple-touch-icon" href="/web-app-manifest-padded-192x192.png" />
        <meta name="apple-mobile-web-app-capable" content="yes" />
      </head>
      <body className={`${gabarito.className} flex min-h-dvh flex-col`}>
        <ViewDensityProvider>
          {/* Navbar */}
          <Navbar version={APP_VERSION} />

          {/* Main Content */}
          <main className="flex-1"> {children}</main>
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
      </body>
    </html>
  );
}
