"use client";

import { cn } from "@/lib/cn";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

// The creator's place in the favorite creators, from 1, 0 when they aren't one
export const useFavoriteRank = (username?: string) =>
  useUserPreferencesStore((state) =>
    username ? state.favoriteCreators.findIndex((name) => name.toLowerCase() === username.toLowerCase()) + 1 : 0
  );

// A small #2 beside a favorite creator's name
export function FavoriteRankBadge({ username, className }: { username?: string; className?: string }) {
  const rank = useFavoriteRank(username);
  if (rank === 0) return null;
  return (
    <span
      title={`Favorite creator #${rank}`}
      aria-label={`Favorite creator #${rank}`}
      className={cn(
        "inline-flex h-4 shrink-0 items-center rounded-full bg-amber-400/15 px-1.5 text-[10px] leading-none font-semibold text-amber-300 tabular-nums",
        className
      )}
    >
      #{rank}
    </span>
  );
}
