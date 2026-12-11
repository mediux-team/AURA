import type { CSSProperties } from "react";

import { ACCENT_FILL, ACCENT_SHAPE, WHITE_SHAPE } from "@/components/layout/aura-logo";

import { cn } from "@/lib/cn";

// The MediUX mark's third shape, the others are the aura mark's. From MediUX's own logo.
const RIGHT_SHAPE =
  "m -2.00018,0 h -10.053646 c -1.233348,0 -2.734678,0.86495452 -3.353314,1.93193 l -13.878518,23.936583 c -0.55413,0.955722 -0.107768,1.730487 0.996978,1.730487 h 10.054541 c 1.233329,0 2.734611,-0.864955 3.353209,-1.93193 L -1.0032253,1.7303928 C -0.44915926,0.77472322 -0.89551109,0 -2.00018,0 Z";

// MediuxLogo is the MediUX mark, with its accent in the page's colour like the aura logo.
// Square by default, tight crops the empty space above and below it.
export function MediuxLogo({
  tight = false,
  className,
  style,
}: {
  tight?: boolean;
  className?: string;
  style?: CSSProperties;
}) {
  return (
    <svg
      viewBox={tight ? "0 24 85.124537 37" : "0 0 85.124537 85.125001"}
      fill="none"
      aria-hidden="true"
      className={cn("block shrink-0", className)}
      style={style}
    >
      <g transform="matrix(1.26246,0,0,1.26246,-18.77461,67.518394)">
        <path d={RIGHT_SHAPE} fill="#ffffff" transform="matrix(1.0555702,0,0,-1.0555702,83.106734,-5.20133)" />
        <path d={WHITE_SHAPE} fill="#ffffff" transform="matrix(1.0555702,0,0,-1.0555702,59.3183,-5.20133)" />
        <path
          d={ACCENT_SHAPE}
          fill={ACCENT_FILL}
          className="transition-[fill] duration-700"
          transform="matrix(1.0555702,0,0,-1.0555702,14.144745,-5.20133)"
        />
      </g>
    </svg>
  );
}
