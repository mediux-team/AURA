import { useLayoutEffect } from "react";
import { createBrowserRouter, useLocation, useNavigationType } from "react-router";

// Each history entry's scroll position
const positions = new Map<string, number>();

// rememberScroll saves where each page was scrolled to as you leave it, before the next page shows
export function rememberScroll(router: ReturnType<typeof createBrowserRouter>) {
  let current = router.state.location.key;
  router.subscribe((state) => {
    if (state.location.key === current) return;
    positions.set(current, window.scrollY);
    current = state.location.key;
  });
}

// ScrollMemory puts Back and Forward where you were. React Router's <ScrollRestoration /> tries once,
// before the page's items have loaded, so this keeps trying until the page is tall enough or you scroll yourself.
export function ScrollMemory() {
  const { key } = useLocation();
  const navigationType = useNavigationType();

  useLayoutEffect(() => {
    const target = navigationType === "POP" ? positions.get(key) : undefined;
    if (!target) return;

    let frame = 0;
    const stopAt = performance.now() + 3000;
    const stop = () => cancelAnimationFrame(frame);
    const tryScroll = () => {
      window.scrollTo(0, target);
      if (Math.abs(window.scrollY - target) > 1 && performance.now() < stopAt) {
        frame = requestAnimationFrame(tryScroll);
      }
    };
    tryScroll();

    // Scrolling yourself stops it
    const options = { once: true, passive: true } as const;
    window.addEventListener("wheel", stop, options);
    window.addEventListener("touchstart", stop, options);
    window.addEventListener("keydown", stop, options);
    return () => {
      stop();
      window.removeEventListener("wheel", stop);
      window.removeEventListener("touchstart", stop);
      window.removeEventListener("keydown", stop);
    };
  }, [key, navigationType]);

  return null;
}
