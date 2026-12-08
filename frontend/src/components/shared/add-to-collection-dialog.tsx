"use client";

import type { CollectionItem } from "@/app/collections/page";
import { makePlural } from "@/helper/make_plural";
import { AddToCollection } from "@/services/mediaserver/add-to-collection";
import { toast } from "sonner";

import { useState } from "react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

import { cn } from "@/lib/cn";

import type { NewCollection } from "@/types/media-and-posters/sets";

// A collection you have and the library's movies it doesn't have
export interface CollectionToAddTo {
  collection: CollectionItem;
  movies: NewCollection["movies"];
}

interface AddToCollectionDialogProps {
  choices: CollectionToAddTo[];
  movieTMDBID: string; // A movie in the TMDB collection
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onAdded?: (collection: CollectionItem) => void; // Called with the collection the movies were added to
}

// Asks which collection gets the movies it doesn't have, without downloading any images
export function AddToCollectionDialog({
  choices,
  movieTMDBID,
  open,
  onOpenChange,
  onAdded,
}: AddToCollectionDialogProps) {
  const [pickedKey, setPickedKey] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const picked = choices.find((c) => c.collection.rating_key === pickedKey) ?? choices[0];

  const handleAdd = async () => {
    if (!picked) return;
    setAdding(true);
    const resp = await AddToCollection({
      movie_tmdb_id: movieTMDBID,
      collection_rating_key: picked.collection.rating_key,
      library_title: picked.collection.library_title ?? "",
    });
    setAdding(false);
    if (resp.status === "error" || !resp.data) {
      toast.error(`Couldn't add to "${picked.collection.title}"`, { description: resp.error?.message });
      return;
    }
    onOpenChange(false);
    toast.success(
      resp.data.added > 0
        ? `Added ${resp.data.added} ${makePlural(resp.data.added, "movie")} to "${picked.collection.title}"`
        : `"${picked.collection.title}" already has the movies`
    );
    onAdded?.(picked.collection);
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (adding) return;
        if (next) setPickedKey(null);
        onOpenChange(next);
      }}
    >
      <DialogContent className="sm:max-w-[520px]">
        <DialogHeader>
          <DialogTitle>Add to Collection</DialogTitle>
          <DialogDescription>
            aura adds the collection&apos;s movies it doesn&apos;t have yet on your media server. No images are
            downloaded.
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-2" role="radiogroup" aria-label="Collection">
          {choices.map((choice) => {
            const selected = choice === picked;
            return (
              <button
                key={choice.collection.rating_key}
                type="button"
                role="radio"
                aria-checked={selected}
                onClick={() => setPickedKey(choice.collection.rating_key)}
                className={cn(
                  "flex cursor-pointer flex-col gap-1 rounded-lg border p-3 text-left transition-colors",
                  selected ? "border-primary bg-primary/10" : "border-border hover:bg-secondary/50"
                )}
              >
                <span className="font-medium">{choice.collection.title}</span>
                <span className="text-xs text-muted-foreground">
                  {[
                    choice.collection.library_title,
                    `${choice.collection.child_count} ${makePlural(choice.collection.child_count, "movie")}`,
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
                <span className="text-xs text-muted-foreground">
                  Adds{" "}
                  {choice.movies
                    .map((movie) => (movie.year ? `${movie.title} (${movie.year})` : movie.title))
                    .join(", ")}
                </span>
              </button>
            );
          })}
        </div>
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="outline" className="cursor-pointer" disabled={adding}>
              Cancel
            </Button>
          </DialogClose>
          <Button className="cursor-pointer" onClick={() => void handleAdd()} disabled={adding || !picked}>
            {adding ? "Adding..." : "Add to Collection"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
