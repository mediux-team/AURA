import { type RefObject, useEffect, useState } from "react";

// usePinned is whether a sticky element is pinned under the navbar, so it can look different once it is
export function usePinned(ref: RefObject<HTMLElement | null>) {
  const [pinned, setPinned] = useState(false);

  useEffect(() => {
    let frame = 0;
    const update = () => {
      frame = 0;
      const element = ref.current;
      if (!element) return;
      const navbarBottom = document.querySelector("nav")?.getBoundingClientRect().bottom ?? 0;
      setPinned(element.getBoundingClientRect().top <= navbarBottom + 1);
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };
    update();
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", schedule);
    };
  }, [ref]);

  return pinned;
}
