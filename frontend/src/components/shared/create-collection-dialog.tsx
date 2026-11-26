"use client";

import type { CollectionItem } from "@/app/collections/page";
import { CreateCollection } from "@/services/mediaserver/create-collection";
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

import type { NewCollection } from "@/types/media-and-posters/sets";

interface CreateCollectionDialogProps {
  newCollection: NewCollection;
  movieTMDBID: string; // A movie in the TMDB collection
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCollectionCreated?: (collection: CollectionItem) => void; // Called with the created or existing collection
}

// Asks before creating a collection on the main media server, without downloading any images
export function CreateCollectionDialog({
  newCollection,
  movieTMDBID,
  open,
  onOpenChange,
  onCollectionCreated,
}: CreateCollectionDialogProps) {
  const [creating, setCreating] = useState(false);

  // Creates the collection, or uses the one the media server has
  const handleCreate = async () => {
    setCreating(true);
    const resp = await CreateCollection({
      movie_tmdb_id: movieTMDBID,
      library_title: newCollection.library_title,
      title: newCollection.title,
    });
    setCreating(false);
    if (resp.status === "error" || !resp.data) {
      toast.error(`Couldn't create "${newCollection.title}"`, { description: resp.error?.message });
      return;
    }
    onOpenChange(false);
    toast.success(
      resp.data.created
        ? `Created "${resp.data.collection.title}"`
        : `"${resp.data.collection.title}" is already on your media server`
    );
    onCollectionCreated?.(resp.data.collection);
  };

  return (
    <Dialog open={open} onOpenChange={(next) => !creating && onOpenChange(next)}>
      <DialogContent className="sm:max-w-[520px]">
        <DialogHeader>
          <DialogTitle>Create &quot;{newCollection.title}&quot;?</DialogTitle>
          <DialogDescription>
            aura creates this collection on your media server in {newCollection.library_title}, with the
            collection&apos;s movies you have there. New movies from the collection are added to it as they arrive. No
            images are downloaded.
          </DialogDescription>
        </DialogHeader>
        <ul className="list-disc space-y-0.5 pl-5 text-sm">
          {newCollection.movies.map((movie) => (
            <li key={movie.tmdb_id}>
              {movie.title}
              {movie.year ? ` (${movie.year})` : ""}
            </li>
          ))}
        </ul>
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="outline" className="cursor-pointer" disabled={creating}>
              Cancel
            </Button>
          </DialogClose>
          <Button className="cursor-pointer" onClick={() => void handleCreate()} disabled={creating}>
            {creating ? "Creating..." : "Create Collection"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
