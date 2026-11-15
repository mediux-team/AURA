"use client";

import { ReturnErrorMessage } from "@/services/api-error-return";
import { RateMediaItem } from "@/services/mediaserver/media-item-rate";
import { Star } from "lucide-react";
import { toast } from "sonner";

import { useEffect, useMemo, useState } from "react";

import { ErrorMessage } from "@/components/shared/error-message";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";

import { cn } from "@/lib/cn";
import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";

import type { APIResponse } from "@/types/api/api-response";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

export type MediaItemRatingModalProps = {
  mediaItem: MediaItem;
  isOpen: boolean;
  onClose: () => void;
};

// Clamp the rating to 0-5 stars, rounded to the nearest step (0.5 for half stars, 1 for whole stars)
const clampToStep = (value: number, step: number) => {
  const clamped = Math.max(0, Math.min(5, value));
  return Math.round(clamped / step) * step;
};

const getInitialRatingFromMediaItem = (mediaItem: MediaItem) => {
  const userGuid = mediaItem.guids?.find((g) => g.provider === "user" && g.rating);
  if (!userGuid?.rating) return 0;

  const parsed = parseFloat(userGuid.rating);
  if (!Number.isFinite(parsed)) return 0;

  // User ratings are on a scale of 10; modal uses 0-5 stars.
  return parsed / 2;
};

// formatStars is a rating like 3 or 3.5
const formatStars = (rating: number) => (rating % 1 === 0 ? rating.toFixed(0) : rating.toFixed(1));

function StarVisual({ fill }: { fill: 0 | 0.5 | 1 }) {
  return (
    <span className="relative inline-flex h-10 w-10">
      <Star className="h-10 w-10 text-muted-foreground/60" strokeWidth={1.5} />
      {fill === 1 && <Star className="absolute inset-0 h-10 w-10 text-yellow-400 fill-yellow-400" strokeWidth={1.5} />}
      {fill === 0.5 && (
        <Star
          className={cn("absolute inset-0 h-10 w-10 text-yellow-400 fill-yellow-400", "[clip-path:inset(0_50%_0_0)]")}
          strokeWidth={1.5}
        />
      )}
    </span>
  );
}

export function MediaItemRatingModal({ mediaItem, isOpen, onClose }: MediaItemRatingModalProps) {
  // Silo only supports whole star ratings
  const mediaServerType = useOnboardingStore((state) => state.status?.current_setup?.media_server?.type);
  const ratingStep = mediaServerType === "Silo" ? 1 : 0.5;

  const [initialRating, setInitialRating] = useState(0);
  const [rating, setRating] = useState<number>(0);
  const [hoverRating, setHoverRating] = useState<number | null>(null);
  const [hoverEnabled, setHoverEnabled] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<APIResponse<unknown> | null>(null);

  useEffect(() => {
    if (!isOpen) return;
    const start = clampToStep(getInitialRatingFromMediaItem(mediaItem), ratingStep);
    setInitialRating(start);
    setRating(start);
    setHoverRating(null);
    setHoverEnabled(false);
    setSaving(false);
    setError(null);
  }, [isOpen, mediaItem, ratingStep]);

  const displayRating = hoverRating !== null && hoverRating > 0.5 ? hoverRating : rating || 0;

  const starFills = useMemo(() => {
    return Array.from({ length: 5 }, (_, i) => {
      const starIndex = i + 1;
      const diff = displayRating - (starIndex - 1);
      if (diff >= 1) return 1 as const;
      if (diff >= 0.5) return 0.5 as const;
      return 0 as const;
    });
  }, [displayRating]);

  const handleSave = async () => {
    try {
      setSaving(true);
      const response = await RateMediaItem(mediaItem, rating);
      if (response.status === "error") {
        throw new Error(response.error?.message || "Unknown error rating media item");
      }
      toast.success(`Rated '${mediaItem.title}' ${formatStars(rating)} / 5`);
      onClose();
    } catch (error) {
      setError(ReturnErrorMessage<unknown>(error));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog
      open={isOpen}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <DialogContent className="max-h-[90vh] w-[calc(100vw-1rem)] max-w-sm overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="text-lg font-semibold">
            Rate {mediaItem.title} ({mediaItem.year})
          </DialogTitle>
          <DialogDescription>Your rating is saved on your media server.</DialogDescription>
        </DialogHeader>

        {/* Stars, half stars where the media server has them */}
        <div className="flex flex-col items-center gap-3 py-4">
          <div
            role="radiogroup"
            aria-label="Rating"
            tabIndex={0}
            className="flex items-center rounded-md outline-none select-none focus-visible:ring-2 focus-visible:ring-ring cursor-pointer"
            onMouseMove={() => {
              if (!hoverEnabled) setHoverEnabled(true);
            }}
            onMouseLeave={() => setHoverRating(null)}
            onKeyDown={(e) => {
              if (e.key === "ArrowRight" || e.key === "ArrowUp") {
                e.preventDefault();
                setHoverRating(null);
                setRating((r) => clampToStep(r + ratingStep, ratingStep));
              } else if (e.key === "ArrowLeft" || e.key === "ArrowDown") {
                e.preventDefault();
                setHoverRating(null);
                setRating((r) => clampToStep(r - ratingStep, ratingStep));
              }
            }}
          >
            {Array.from({ length: 5 }, (_, i) => {
              const starNumber = i + 1;
              return (
                <span key={starNumber} className="relative inline-flex">
                  <button
                    type="button"
                    tabIndex={-1}
                    className="absolute inset-y-0 left-0 w-1/2 z-10 cursor-pointer"
                    aria-label={`${clampToStep(starNumber - 0.5, ratingStep)} stars`}
                    onMouseEnter={() => {
                      if (hoverEnabled) setHoverRating(clampToStep(starNumber - 0.5, ratingStep));
                    }}
                    onClick={() => setRating(clampToStep(starNumber - 0.5, ratingStep))}
                  />
                  <button
                    type="button"
                    tabIndex={-1}
                    className="absolute inset-y-0 right-0 w-1/2 z-10 cursor-pointer"
                    aria-label={`${starNumber} stars`}
                    onMouseEnter={() => {
                      if (hoverEnabled) setHoverRating(starNumber);
                    }}
                    onClick={() => setRating(starNumber)}
                  />
                  <span className="p-1">
                    <StarVisual fill={starFills[i]} />
                  </span>
                </span>
              );
            })}
          </div>

          <p className="text-sm text-muted-foreground tabular-nums" aria-live="polite">
            {displayRating > 0 ? `${formatStars(displayRating)} out of 5` : "Not rated"}
          </p>

          <div className="flex items-center gap-4 text-sm">
            <button
              type="button"
              className="text-muted-foreground hover:text-foreground disabled:opacity-40 cursor-pointer disabled:cursor-default"
              onClick={() => {
                setHoverRating(null);
                setRating(0);
              }}
              disabled={saving || rating === 0}
            >
              Clear
            </button>
            <button
              type="button"
              className="text-muted-foreground hover:text-foreground disabled:opacity-40 cursor-pointer disabled:cursor-default"
              onClick={() => {
                setHoverRating(null);
                setRating(initialRating);
              }}
              disabled={saving || rating === initialRating}
            >
              Reset
            </button>
          </div>
        </div>

        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={onClose} disabled={saving}>
            Cancel
          </Button>
          <Button type="button" onClick={handleSave} disabled={saving || rating === initialRating}>
            {saving ? "Saving..." : "Save"}
          </Button>
        </div>

        {error && <ErrorMessage error={error} />}
      </DialogContent>
    </Dialog>
  );
}
