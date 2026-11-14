"use client";

import { ReturnErrorMessage } from "@/services/api-error-return";
import { GetSetByID } from "@/services/mediux/get-set-by-id";

import { Suspense, useEffect, useState } from "react";

import { useParams, useSearchParams } from "next/navigation";

import { ErrorMessage } from "@/components/shared/error-message";
import Loader from "@/components/shared/loader";
import { ShowFullSetsDisplay } from "@/components/shared/show-full-set";

import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { usePosterSetsStore } from "@/lib/stores/global-store-poster-sets";

import type { APIResponse } from "@/types/api/api-response";
import type { BaseSetInfo, IncludedItem, SetRef } from "@/types/media-and-posters/sets";
import type { TYPE_DB_SET_TYPE_OPTIONS } from "@/types/ui-options";

// The set types the set page can get from MediUX
const SET_TYPES: string[] = ["show", "movie", "collection"];

interface ShownSet {
  baseInfo: BaseSetInfo;
  posterSets: SetRef[];
  includedItems: { [tmdb_id: string]: IncludedItem };
}

const SetPageContent = () => {
  const params = useParams<{ "set-id": string }>();
  const searchParams = useSearchParams();
  const setID = decodeURIComponent(params["set-id"] ?? "");

  const stored = usePosterSetsStore();
  const storedMediaItem = useMediaStore((state) => state.mediaItem);
  const storedIsThisSet = stored.hasHydrated && stored.setBaseInfo.id === setID;

  // What the link says about the set, or the stored set and item when it doesn't say
  const setType = searchParams.get("type") ?? (storedIsThisSet ? stored.setBaseInfo.type : "");
  const libraryTitle = searchParams.get("library") ?? (storedIsThisSet ? (storedMediaItem?.library_title ?? "") : "");
  const tmdbID = searchParams.get("tmdb_id") ?? (storedIsThisSet ? (storedMediaItem?.tmdb_id ?? "") : "");
  const edition = searchParams.get("edition") ?? (storedIsThisSet ? (storedMediaItem?.edition ?? "") : "");

  const [latest, setLatest] = useState<ShownSet | null>(null);
  const [error, setError] = useState<APIResponse<unknown> | null>(null);
  const [loading, setLoading] = useState(true);

  // The set is always loaded from MediUX, as the stored set can be old
  useEffect(() => {
    if (!stored.hasHydrated) return;
    let cancelled = false;
    setLatest(null);
    setError(null);
    setLoading(true);

    // A box set isn't one set, it's shown as it was stored
    if (setType && !SET_TYPES.includes(setType)) {
      setLoading(false);
      return;
    }
    if (!libraryTitle) {
      setError(
        ReturnErrorMessage("This link doesn't say which library the set is for, open the set from a media item")
      );
      setLoading(false);
      return;
    }

    void (async () => {
      const response = await GetSetByID(libraryTitle, tmdbID, setID, setType as TYPE_DB_SET_TYPE_OPTIONS, edition);
      if (cancelled) return;
      if (response.status === "error" || !response.data?.set?.id) {
        setError(response);
      } else {
        const set = response.data.set;
        setLatest({
          baseInfo: {
            id: set.id,
            title: set.title,
            type: set.type,
            user_created: set.user_created,
            date_created: set.date_created,
            date_updated: set.date_updated,
            popularity: set.popularity,
            popularity_global: set.popularity_global,
          },
          posterSets: [set],
          includedItems: response.data.included_items ?? {},
        });
      }
      setLoading(false);
    })();

    return () => {
      cancelled = true;
    };
  }, [stored.hasHydrated, setID, setType, libraryTitle, tmdbID, edition]);

  // The stored set shows while the latest loads, when it's this set
  const shown: ShownSet | null =
    latest ??
    (storedIsThisSet
      ? { baseInfo: stored.setBaseInfo, posterSets: stored.posterSets || [], includedItems: stored.includedItems }
      : null);

  if (!shown) {
    if (error) {
      return (
        <div className="flex flex-col items-center p-6 gap-4">
          <ErrorMessage error={error} />
        </div>
      );
    }
    return <Loader className="mt-10" message={loading ? "Loading the set..." : "Set not found"} />;
  }

  return (
    <ShowFullSetsDisplay
      baseSetInfo={shown.baseInfo}
      posterSets={shown.posterSets}
      includedItems={shown.includedItems}
      dimNotFound={true}
    />
  );
};

// useSearchParams needs a Suspense boundary
const SetPage = () => (
  <Suspense fallback={<Loader className="mt-10" message="Loading the set..." />}>
    <SetPageContent />
  </Suspense>
);

export default SetPage;
