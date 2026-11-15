"use client";

import { useMemo } from "react";

import { AssetImage } from "@/components/shared/asset-image";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

interface ViewCurrentImagesModalProps {
  mediaItem: MediaItem;
  isOpen: boolean;
  onClose: () => void;
}

export function ViewCurrentImagesModal({ mediaItem, isOpen, onClose }: ViewCurrentImagesModalProps) {
  // The images are loaded again each time the window opens, not on every redraw
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const cacheBust = useMemo(() => Date.now(), [isOpen]);

  if (!mediaItem || !mediaItem.series || !mediaItem.series.seasons) return null;

  const seasons = [...mediaItem.series.seasons].sort((a, b) => a.season_number - b.season_number);
  const imageURL = (ratingKey: string, imageType: string) =>
    `/api/images/media/item?rating_key=${mediaItem.rating_key}&image_rating_key=${ratingKey}&image_type=${imageType}&cb=${cacheBust}`;

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-h-[85vh] w-[calc(100vw-1rem)] max-w-3xl overflow-x-hidden overflow-y-auto p-4 sm:p-6">
        {/* Header */}
        <div className="flex items-center gap-4 pr-8">
          <AssetImage
            image={`/api/images/media/item?rating_key=${mediaItem.rating_key}&image_type=poster&cb=${cacheBust}`}
            imageType="url"
            aspect="poster"
            className="w-14 shrink-0 sm:w-16"
          />
          <div className="min-w-0">
            <DialogTitle className="truncate text-xl font-semibold sm:text-2xl">{mediaItem.title}</DialogTitle>
            <DialogDescription>The images on your media server now</DialogDescription>
          </div>
        </div>

        <Tabs defaultValue="season-posters" className="min-w-0">
          <TabsList>
            <TabsTrigger value="season-posters">Season posters</TabsTrigger>
            <TabsTrigger value="titlecards">Title cards</TabsTrigger>
          </TabsList>

          {/* Season posters */}
          <TabsContent value="season-posters" className="mt-4">
            <div className="grid grid-cols-3 gap-3 sm:grid-cols-4">
              {seasons.map((season) => (
                <figure key={season.rating_key} className="flex min-w-0 flex-col gap-1.5">
                  <AssetImage image={imageURL(season.rating_key, "poster")} imageType="url" aspect="poster" />
                  <figcaption className="truncate text-xs text-muted-foreground">{season.title}</figcaption>
                </figure>
              ))}
            </div>
          </TabsContent>

          {/* Title cards, by season */}
          <TabsContent value="titlecards" className="mt-4 flex flex-col gap-6">
            {seasons
              .filter((season) => (season.episodes ?? []).length > 0)
              .map((season) => (
                <section key={season.rating_key} className="flex min-w-0 flex-col gap-3">
                  <h3 className="text-sm font-semibold">
                    {season.title}
                    <span className="ml-2 font-normal text-muted-foreground">
                      {season.episodes.length} {season.episodes.length === 1 ? "episode" : "episodes"}
                    </span>
                  </h3>
                  <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                    {[...season.episodes]
                      .sort((a, b) => a.episode_number - b.episode_number)
                      .map((episode) => (
                        <figure key={episode.rating_key} className="flex min-w-0 flex-col gap-1.5">
                          <AssetImage
                            image={imageURL(episode.rating_key, "thumb")}
                            imageType="url"
                            aspect="titlecard"
                          />
                          <figcaption className="truncate text-xs text-muted-foreground">
                            {episode.episode_number}. {episode.title}
                          </figcaption>
                        </figure>
                      ))}
                  </div>
                </section>
              ))}
          </TabsContent>
        </Tabs>
      </DialogContent>
    </Dialog>
  );
}
