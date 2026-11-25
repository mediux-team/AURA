"use client";

import { useEffect, useState } from "react";

import { cn } from "@/lib/cn";

// The style of a floating button, one part of the pill: a round icon on phones, with a label on bigger screens
export const floatingButtonClass = cn(
  "inline-flex h-10 w-10 shrink-0 cursor-pointer items-center justify-center gap-1.5 rounded-full text-xs font-medium text-foreground transition-colors",
  "outline-none hover:bg-muted/60 hover:text-primary focus-visible:ring-2 focus-visible:ring-primary",
  "sm:h-9 sm:w-auto sm:px-3.5 [&_svg]:h-4 [&_svg]:w-4 [&_svg]:text-primary"
);

// The gap kept between the buttons and the footer when it's in view
const FOOTER_GAP_PX = 12;

// FloatingButtons holds Jump to Top and a page's Refresh button in the bottom right corner.
// When the footer scrolls into view they move up above it, so they don't cover its links.
export function FloatingButtons({ children }: { children: React.ReactNode }) {
  const [footerLift, setFooterLift] = useState(0);

  useEffect(() => {
    let frame = 0;
    const update = () => {
      frame = 0;
      const footer = document.querySelector("footer");
      const visible = footer ? window.innerHeight - footer.getBoundingClientRect().top : 0;
      setFooterLift(visible > 0 ? Math.round(visible) + FOOTER_GAP_PX : 0);
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };
    update();
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);
    // The footer moves as a page's content loads
    const observer = new ResizeObserver(schedule);
    observer.observe(document.body);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", schedule);
      observer.disconnect();
    };
  }, []);

  return (
    <div
      id="floating-buttons"
      style={{ "--footer-lift": `${footerLift}px` } as React.CSSProperties}
      className={cn(
        "fixed right-3 z-100 flex items-center gap-0.5 empty:hidden",
        // Hidden while a modal or menu is open, so it doesn't cover it
        "in-data-scroll-locked:hidden",
        // Above the footer when it's in view, and above the iPhone home bar
        "bottom-[max(calc(1.25rem+env(safe-area-inset-bottom,0px)),var(--footer-lift))] sm:bottom-[max(3.75rem,var(--footer-lift))]",
        // One frosted pill
        "rounded-full bg-background/80 p-0.5 shadow-lg shadow-black/30 ring-1 ring-inset ring-border/70 backdrop-blur-xl"
      )}
    >
      {children}
    </div>
  );
}
