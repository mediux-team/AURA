"use client";

import { formatTimeAgo } from "@/helper/format-date-last-updates";
import { makePlural } from "@/helper/make_plural";
import {
  CancelCollectionSuggestionsScan,
  type CollectionSuggestion,
  type CollectionSuggestions,
  CreateSuggestedCollections,
  GetCollectionSuggestions,
  ScanCollectionSuggestions,
} from "@/services/mediaserver/collection-suggestions";
import { ImageOff, RefreshCcw, Sparkles } from "lucide-react";
import { toast } from "sonner";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { showProgressToast } from "@/components/layout/background-tasks";
import { AssetImage } from "@/components/shared/asset-image";
import { ChoiceChips, ToggleChips } from "@/components/shared/filter-panel";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";

import { cn } from "@/lib/cn";
import { useRunningTask, useShowTaskProgress, useTask, useTasksStore } from "@/lib/stores/global-store-tasks";

import type { BackgroundTask } from "@/types/tasks";

type MinMovies = "" | "3" | "4" | "5";

const MIN_MOVIES_OPTIONS: { value: Exclude<MinMovies, "">; label: string }[] = [
  { value: "3", label: "3 or more" },
  { value: "4", label: "4 or more" },
  { value: "5", label: "5 or more" },
];

const keyOf = (s: CollectionSuggestion) => `${s.tmdb_id}|${s.library_title}`;
// Which favorite creator has which images, like "Poster and backdrop by willtong93"
const imagesText = (s: CollectionSuggestion) => {
  const byCreator = new Map<string, string[]>();
  for (const images of s.images ?? []) {
    const types = byCreator.get(images.creator) ?? [];
    for (const type of images.types) types.push(type === "collection_poster" ? "poster" : "backdrop");
    byCreator.set(images.creator, types);
  }
  const text = [...byCreator].map(([creator, types]) => `${types.join(" and ")} by ${creator}`).join(", ");
  return text.charAt(0).toUpperCase() + text.slice(1);
};

const movieList = (s: CollectionSuggestion) =>
  s.movies.map((m) => (m.year ? `${m.title} (${m.year})` : m.title)).join(", ");

// A task's progress, like "Checking movies: 1,204 of 3,168"
function TaskProgress({ task, label }: { task: BackgroundTask; label: string }) {
  const percent = task.total > 0 ? Math.round((task.done / task.total) * 100) : 0;
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-baseline justify-between gap-3 text-sm">
        <span className="font-medium">{task.step || label}</span>
        {task.total > 0 && (
          <span className="text-muted-foreground tabular-nums">
            {task.done.toLocaleString()} of {task.total.toLocaleString()}
          </span>
        )}
      </div>
      <Progress value={percent} />
      {task.current && <span className="truncate text-xs text-muted-foreground">{task.current}</span>}
    </div>
  );
}

interface CollectionSuggestionsModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated?: () => void; // Called when collections were created, to show them
}

// Finds the collections your movie libraries could have and creates the ones you pick, both in the background
export function CollectionSuggestionsModal({ open, onOpenChange, onCreated }: CollectionSuggestionsModalProps) {
  const [data, setData] = useState<CollectionSuggestions | null>(null);
  const [loadError, setLoadError] = useState("");
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [minMovies, setMinMovies] = useState<MinMovies>("");
  const [libraries, setLibraries] = useState<string[]>([]);
  const [scanTaskId, setScanTaskId] = useState<string | null>(null);
  const [createTaskId, setCreateTaskId] = useState<string | null>(null);
  const [downloadImages, setDownloadImages] = useState(true);

  const runningScan = useRunningTask("collection_suggestions");
  const runningCreate = useRunningTask("create_collections");
  const scanTask = useTask(scanTaskId) ?? runningScan;
  const createTask = useTask(createTaskId) ?? runningCreate;
  const scanning = scanTask?.running ?? false;
  const creating = createTask?.running ?? false;

  const load = useCallback(async () => {
    const response = await GetCollectionSuggestions();
    if (response.status === "error" || !response.data) {
      setLoadError(response.error?.message || "Unknown error");
      return;
    }
    setLoadError("");
    setData(response.data);
    if (response.data.scan) setScanTaskId(response.data.scan.id);
    // Only the suggestions still there stay picked
    const keys = new Set(response.data.suggestions.map(keyOf));
    setSelected((prev) => new Set([...prev].filter((key) => keys.has(key))));
  }, []);

  useEffect(() => {
    if (open) void load();
  }, [open, load]);

  // The scan's progress is in a notification while this is closed
  useShowTaskProgress("collection_suggestions", open);
  useEffect(() => {
    const scan = Object.values(useTasksStore.getState().tasks).find(
      (task) => task.kind === "collection_suggestions" && task.running
    );
    if (!scan) return;
    if (open) toast.dismiss(scan.id);
    else showProgressToast(scan);
  }, [open]);

  // The suggestions are read again when a scan or a create finishes
  const scanRunning = useRef(false);
  useEffect(() => {
    if (scanRunning.current && !scanning) void load();
    scanRunning.current = scanning;
  }, [scanning, load]);
  const createRunning = useRef(false);
  useEffect(() => {
    if (createRunning.current && !creating) {
      void load();
      onCreated?.();
    }
    createRunning.current = creating;
  }, [creating, load, onCreated]);

  const startScan = async () => {
    const response = await ScanCollectionSuggestions();
    if (response.status === "error" || !response.data) {
      toast.error("Couldn't start the scan", { description: response.error?.message });
      return;
    }
    setScanTaskId(response.data.task.id);
  };

  const [cancelling, setCancelling] = useState(false);
  const cancelScan = async () => {
    setCancelling(true);
    const response = await CancelCollectionSuggestionsScan();
    setCancelling(false);
    if (response.status === "error") {
      toast.error("Couldn't cancel the scan", { description: response.error?.message });
    }
  };

  const suggestions = useMemo(() => data?.suggestions ?? [], [data]);
  const libraryTitles = useMemo(() => [...new Set(suggestions.map((s) => s.library_title))].sort(), [suggestions]);
  const inLibraries = useCallback(
    (s: CollectionSuggestion) => libraries.length === 0 || libraries.includes(s.library_title),
    [libraries]
  );
  const shown = suggestions.filter((s) => s.movies.length >= (Number(minMovies) || 0) && inLibraries(s));

  // Only the chips with suggestions for the other filter's choice
  const minMoviesOptions = MIN_MOVIES_OPTIONS.filter((option) =>
    suggestions.some((s) => inLibraries(s) && s.movies.length >= Number(option.value))
  );
  const libraryOptions = libraryTitles.filter((title) =>
    suggestions.some((s) => s.library_title === title && s.movies.length >= (Number(minMovies) || 0))
  );

  // A choice left without suggestions after a scan or a create is cleared
  useEffect(() => {
    if (minMovies && !minMoviesOptions.some((option) => option.value === minMovies)) setMinMovies("");
  }, [minMovies, minMoviesOptions]);
  useEffect(() => {
    const kept = libraryOptions.length > 1 ? libraries.filter((title) => libraryOptions.includes(title)) : [];
    if (kept.length !== libraries.length) setLibraries(kept);
  }, [libraries, libraryOptions]);
  const shownSelected = shown.filter((s) => selected.has(keyOf(s)));
  const allShownSelected = shown.length > 0 && shownSelected.length === shown.length;

  const toggle = (s: CollectionSuggestion) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(keyOf(s))) next.delete(keyOf(s));
      else next.add(keyOf(s));
      return next;
    });

  const toggleAllShown = () =>
    setSelected((prev) => {
      const next = new Set(prev);
      for (const s of shown) {
        if (allShownSelected) next.delete(keyOf(s));
        else next.add(keyOf(s));
      }
      return next;
    });

  const createSelected = async () => {
    const picks = suggestions
      .filter((s) => selected.has(keyOf(s)))
      .map((s) => ({ tmdb_id: s.tmdb_id, library_title: s.library_title }));
    const response = await CreateSuggestedCollections(picks, downloadImages && selectedWithImages > 0);
    if (response.status === "error" || !response.data) {
      toast.error("Couldn't create the collections", { description: response.error?.message });
      return;
    }
    setCreateTaskId(response.data.task.id);
    setSelected(new Set());
  };

  const selectedCount = suggestions.filter((s) => selected.has(keyOf(s))).length;
  const selectedWithImages = suggestions.filter((s) => selected.has(keyOf(s)) && (s.images?.length ?? 0) > 0).length;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[90dvh] flex-col gap-4 max-sm:max-h-[95dvh] max-sm:max-w-[calc(100%-1rem)] max-sm:gap-3 max-sm:p-4 sm:max-w-[640px]">
        <DialogHeader>
          <DialogTitle>Collections to Create</DialogTitle>
          {/* Only for screen readers on phones, to leave room for the list */}
          <DialogDescription className="max-sm:sr-only">
            Collections your movie libraries could have: TMDB collections with sets on MediUX, with at least 2 of their
            movies in a library and no collection for them yet. Box sets like a franchise collection don&apos;t count.
          </DialogDescription>
        </DialogHeader>

        {loadError ? (
          <p className="text-sm text-destructive">{loadError}</p>
        ) : !data ? (
          <div className="flex flex-col gap-2">
            {Array.from({ length: 4 }, (_, i) => (
              <Skeleton key={i} className="h-14 w-full rounded-lg" />
            ))}
          </div>
        ) : scanning && scanTask ? (
          <div className="flex flex-col gap-3 rounded-lg border p-4">
            <TaskProgress task={scanTask} label="Scanning" />
            <p className="text-xs text-muted-foreground">
              Each movie&apos;s collection is looked up on MediUX, so the first scan takes a few minutes. You can close
              this, aura tells you when it&apos;s done.
            </p>
            <Button
              variant="outline"
              size="sm"
              className="cursor-pointer self-end"
              onClick={() => void cancelScan()}
              disabled={cancelling}
            >
              {cancelling ? "Cancelling..." : "Cancel scan"}
            </Button>
          </div>
        ) : !data.scanned_at ? (
          <div className="flex flex-col items-center gap-3 rounded-lg border p-6 text-center">
            <Sparkles className="h-6 w-6 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">
              Scan your movie libraries to find the collections they could have. It runs in the background, so you can
              come back when it&apos;s done.
            </p>
            <Button className="cursor-pointer" onClick={() => void startScan()}>
              Scan
            </Button>
          </div>
        ) : (
          <>
            {/* When it was scanned, and the filters */}
            <div className="flex flex-col gap-3">
              <div className="flex items-center justify-between gap-3 text-xs text-muted-foreground">
                <span>
                  Scanned {formatTimeAgo(data.scanned_at)} · {data.movies_checked.toLocaleString()}{" "}
                  {makePlural(data.movies_checked, "movie")}
                  <span className="max-sm:hidden"> checked</span>
                </span>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 cursor-pointer gap-1.5 text-xs"
                  onClick={() => void startScan()}
                  disabled={creating}
                >
                  <RefreshCcw className="h-3.5 w-3.5" />
                  Scan again
                </Button>
              </div>
              {suggestions.length > 0 && (
                <div className="flex flex-wrap items-center gap-2">
                  {minMoviesOptions.length > 0 && (
                    <ChoiceChips
                      options={minMoviesOptions}
                      value={minMovies}
                      onChange={setMinMovies}
                      anyLabel="2 or more"
                    />
                  )}
                  {libraryOptions.length > 1 && (
                    <ToggleChips
                      options={libraryOptions.map((title) => ({ value: title, label: title }))}
                      values={libraries}
                      onChange={setLibraries}
                    />
                  )}
                </div>
              )}
            </div>

            {/* The suggestions */}
            {suggestions.length === 0 ? (
              <p className="py-6 text-center text-sm text-muted-foreground">
                Your movie libraries already have a collection for every collection with sets on MediUX.
              </p>
            ) : shown.length === 0 ? (
              <p className="py-6 text-center text-sm text-muted-foreground">No suggestions with these filters.</p>
            ) : (
              <div className="flex min-h-0 flex-col gap-2">
                <label className="flex cursor-pointer items-center gap-3 px-3 text-sm">
                  <Checkbox checked={allShownSelected} onCheckedChange={toggleAllShown} disabled={creating} />
                  <span>
                    Select all {shown.length} {makePlural(shown.length, "collection")}
                  </span>
                </label>
                <div className="-mx-1 flex min-h-0 flex-col gap-2 overflow-y-auto px-1">
                  {shown.map((s) => {
                    const checked = selected.has(keyOf(s));
                    return (
                      <label
                        key={keyOf(s)}
                        className={cn(
                          "flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors max-sm:p-2.5",
                          checked ? "border-primary bg-primary/10" : "border-border hover:bg-secondary/50"
                        )}
                      >
                        <Checkbox
                          className="mt-0.5"
                          checked={checked}
                          onCheckedChange={() => toggle(s)}
                          disabled={creating}
                        />
                        {/* The favorite creator's poster */}
                        <div className="w-12 shrink-0 max-sm:w-10">
                          {s.poster ? (
                            <AssetImage image={s.poster} imageType="mediux" aspect="poster" className="w-full" />
                          ) : (
                            <div className="flex aspect-[2/3] w-full items-center justify-center rounded-md border text-muted-foreground">
                              <ImageOff className="h-4 w-4" />
                            </div>
                          )}
                        </div>
                        <span className="flex min-w-0 flex-col gap-0.5">
                          <span className="font-medium [overflow-wrap:anywhere]">{s.title}</span>
                          <span className="text-xs text-muted-foreground">
                            {[
                              libraryTitles.length > 1 ? s.library_title : "",
                              `${s.movies.length} of ${s.movie_count} ${makePlural(s.movie_count, "movie")}`,
                              `${s.set_count} ${makePlural(s.set_count, "set")} on MediUX`,
                            ]
                              .filter(Boolean)
                              .join(" · ")}
                          </span>
                          {(s.images?.length ?? 0) > 0 && <span className="text-xs text-primary">{imagesText(s)}</span>}
                          {/* Two lines at most, one on phones, all of them on hover */}
                          <span
                            className="line-clamp-2 text-xs text-muted-foreground max-sm:line-clamp-1"
                            title={movieList(s)}
                          >
                            {movieList(s)}
                          </span>
                        </span>
                      </label>
                    );
                  })}
                </div>
              </div>
            )}

            {/* Images for the picked collections that a favorite creator has them for */}
            {selectedWithImages > 0 && !creating && (
              <label className="flex cursor-pointer items-start gap-3 px-3 text-sm">
                <Checkbox
                  className="mt-0.5"
                  checked={downloadImages}
                  onCheckedChange={(checked) => setDownloadImages(checked === true)}
                />
                <span className="flex flex-col gap-0.5">
                  <span>Download images from your favorite creators</span>
                  <span className="text-xs text-muted-foreground">
                    {selectedWithImages} of the {selectedCount} picked {selectedWithImages === 1 ? "has" : "have"} a
                    poster or backdrop from them. They&apos;re saved to Saved Collections.
                  </span>
                </span>
              </label>
            )}

            {creating && createTask && (
              <div className="rounded-lg border p-3">
                <TaskProgress task={createTask} label="Creating" />
              </div>
            )}
          </>
        )}

        {/* Side by side on phones too */}
        <DialogFooter className="max-sm:flex-row">
          <Button variant="outline" className="cursor-pointer max-sm:flex-1" onClick={() => onOpenChange(false)}>
            Close
          </Button>
          {data?.scanned_at && !scanning && (
            <Button
              className="cursor-pointer max-sm:flex-1"
              onClick={() => void createSelected()}
              disabled={selectedCount === 0 || creating}
            >
              {creating
                ? "Creating..."
                : `Create ${selectedCount > 0 ? `${selectedCount} ` : ""}${makePlural(selectedCount || 2, "collection")}`}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
