"use client";

import { ArrowUp } from "lucide-react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";

import { useEffect, useState } from "react";

import { floatingButtonClass } from "@/components/layout/floating-buttons";

import { cn } from "@/lib/cn";

// How far down the page it shows
const SCROLL_THRESHOLD_PX = 300;

export function JumpToTop() {
  const [isVisible, setIsVisible] = useState(false);
  const reduceMotion = useReducedMotion();

  useEffect(() => {
    let frame = 0;
    const update = () => {
      frame = 0;
      setIsVisible(window.scrollY > SCROLL_THRESHOLD_PX);
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };
    update();
    window.addEventListener("scroll", schedule, { passive: true });
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("scroll", schedule);
    };
  }, []);

  return (
    <AnimatePresence initial={false}>
      {isVisible && (
        <motion.button
          type="button"
          className={cn(floatingButtonClass, "order-first")}
          onClick={() => window.scrollTo({ top: 0, behavior: reduceMotion ? "auto" : "smooth" })}
          aria-label="Jump to top"
          title="Jump to top"
          initial={{ opacity: 0, y: reduceMotion ? 0 : 8, scale: reduceMotion ? 1 : 0.95 }}
          animate={{ opacity: 1, y: 0, scale: 1 }}
          exit={{ opacity: 0, y: reduceMotion ? 0 : 8, scale: reduceMotion ? 1 : 0.95 }}
          transition={{ duration: 0.18, ease: "easeOut" }}
        >
          <ArrowUp />
          <span className="hidden sm:inline">Jump to Top</span>
        </motion.button>
      )}
    </AnimatePresence>
  );
}
