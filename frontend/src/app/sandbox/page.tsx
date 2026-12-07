"use client";

import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { formatImageTypeLabel } from "@/helper/format-image-type";
import { setPageHref } from "@/helper/set-page-href";
import {
  type SandboxChange,
  type SandboxRecheckResult,
  type SandboxState,
  addSandboxFailure,
  clearSandboxFailures,
  findSavedItems,
  getSandboxState,
  recheckSandboxItem,
  setSandboxDelay,
  simulateSandboxChange,
} from "@/services/dev/sandbox";
import {
  CircleAlert,
  CircleCheck,
  CircleMinus,
  CircleX,
  Clock,
  FileVideo,
  FlaskConical,
  Loader2,
  MousePointerClick,
  Play,
  Plus,
  RefreshCw,
  Search,
  Sparkles,
  TriangleAlert,
} from "lucide-react";
import { toast } from "sonner";

import { useEffect, useState } from "react";

import Link from "next/link";

import { AssetImage } from "@/components/shared/asset-image";
import { CreatorAvatar } from "@/components/shared/creator-avatar";
import { selectedTypesList } from "@/components/shared/item-card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

import { IS_DEV_BUILD } from "@/lib/build-info";
import { cn } from "@/lib/cn";

import type { DBPosterSetDetail, DBSavedItem } from "@/types/database/db-poster-set";
import type { ImageFile } from "@/types/media-and-posters/sets";

// The image types a failure can be for
const FAILURE_TYPES = [
  { value: "poster", label: "Posters" },
  { value: "backdrop", label: "Backdrops" },
  { value: "season_poster", label: "Season posters" },
  { value: "special_season_poster", label: "Special season posters" },
  { value: "titlecard", label: "Title cards" },
];

// The order a set's images are shown in
const IMAGE_TYPE_ORDER = ["poster", "season_poster", "special_season_poster", "backdrop", "titlecard"];

// The look of each check result
const RESULT_STYLES: Record<string, { icon: typeof CircleCheck; className: string }> = {
  success: { icon: CircleCheck, className: "border-green-500/40 bg-green-500/10 text-green-500" },
  warning: { icon: TriangleAlert, className: "border-yellow-500/40 bg-yellow-500/10 text-yellow-500" },
  error: { icon: CircleX, className: "border-red-500/40 bg-red-500/10 text-red-500" },
  skipped: { icon: CircleMinus, className: "border-muted-foreground/30 bg-muted/40 text-muted-foreground" },
};

// itemKey is the item as the sandbox finds it
const itemKey = (item: DBSavedItem) => ({
  tmdb_id: item.media_item.tmdb_id,
  library_title: item.media_item.library_title,
  edition: item.media_item.edition ?? "",
});

const itemName = (item: DBSavedItem) =>
  `${item.media_item.title} (${item.media_item.library_title}${item.media_item.edition ? ` · ${item.media_item.edition}` : ""})`;

const isWide = (image: ImageFile) => image.type === "backdrop" || image.type === "titlecard";

// sortedImages is the set's images, posters first and title cards by episode
const sortedImages = (images: ImageFile[]) =>
  [...images].sort(
    (a, b) =>
      IMAGE_TYPE_ORDER.indexOf(a.type) - IMAGE_TYPE_ORDER.indexOf(b.type) ||
      (a.season_number ?? 0) - (b.season_number ?? 0) ||
      (a.episode_number ?? 0) - (b.episode_number ?? 0)
  );

const imageLabel = (image: ImageFile) =>
  formatImageTypeLabel({
    image_type: image.type,
    season_number: image.season_number,
    episode_number: image.episode_number,
  }) || image.type;

function ResultBadge({ result }: { result: string }) {
  const style = RESULT_STYLES[result] ?? RESULT_STYLES.skipped;
  const Icon = style.icon;
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium capitalize",
        style.className
      )}
    >
      <Icon className="h-3.5 w-3.5" />
      {result}
    </span>
  );
}

// The test sandbox, only in dev builds
export default function SandboxPage() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<DBSavedItem[]>([]);
  const [item, setItem] = useState<DBSavedItem | null>(null);
  const [state, setState] = useState<SandboxState | null>(null);
  const [delay, setDelay] = useState("0");
  const [failureTypes, setFailureTypes] = useState<string[]>([]);
  const [failureCount, setFailureCount] = useState("1");
  const [failureReason, setFailureReason] = useState("");
  const [recheck, setRecheck] = useState<SandboxRecheckResult | null>(null);
  const [busy, setBusy] = useState(false);
  const [checking, setChecking] = useState(false);
  const [searching, setSearching] = useState(false);

  useEffect(() => {
    if (!IS_DEV_BUILD) return;
    getSandboxState().then((response) => {
      if (response.status === "success" && response.data) {
        setState(response.data);
        setDelay(String(response.data.delay_seconds));
      }
    });
  }, []);

  // Searches 500 ms after the title stops changing
  useEffect(() => {
    const title = query.trim();
    if (!IS_DEV_BUILD || !title) return;
    let stale = false;
    const timer = setTimeout(async () => {
      setSearching(true);
      const response = await findSavedItems({ title });
      if (stale) return;
      setSearching(false);
      if (response.status === "error") return toast.error(response.error?.message || "Search failed");
      setResults(response.data?.items ?? []);
    }, 500);
    return () => {
      stale = true;
      clearTimeout(timer);
    };
  }, [query]);

  if (!IS_DEV_BUILD) {
    return <p className="p-6 text-muted-foreground">The test sandbox is only in dev builds.</p>;
  }

  // reload gets the item's saved data again, after a change
  const reload = async (current: DBSavedItem) => {
    const key = itemKey(current);
    const response = await findSavedItems({ tmdbID: key.tmdb_id, library: key.library_title });
    const latest = response.data?.items.find((saved) => (saved.media_item.edition ?? "") === key.edition);
    setItem(latest ?? null);
  };

  const simulate = async (change: Omit<SandboxChange, "tmdb_id" | "library_title" | "edition">, label: string) => {
    if (!item) return;
    setBusy(true);
    const response = await simulateSandboxChange({ ...itemKey(item), ...change });
    setBusy(false);
    if (response.status === "error") return toast.error(response.error?.message || "The change failed");
    toast.success(`${label}. Run the Auto Download check to see what it does.`);
    await reload(item);
  };

  const runRecheck = async () => {
    if (!item) return;
    setBusy(true);
    setChecking(true);
    const response = await recheckSandboxItem(itemKey(item));
    setBusy(false);
    setChecking(false);
    if (response.status === "error") return toast.error(response.error?.message || "The check failed");
    setRecheck(response.data ?? null);
    await reload(item);
  };

  const saveDelay = async () => {
    const seconds = Number(delay);
    const response = await setSandboxDelay(Number.isFinite(seconds) ? seconds : 0);
    if (response.status === "error") return toast.error(response.error?.message || "Saving the wait failed");
    setState(response.data ?? null);
    toast.success(seconds > 0 ? `Each image download waits ${seconds} seconds` : "Image downloads don't wait");
  };

  const addFailure = async () => {
    if (!item) return;
    const response = await addSandboxFailure({
      ...itemKey(item),
      title: item.media_item.title,
      types: failureTypes,
      remaining: Math.max(0, Number(failureCount) || 0),
      reason: failureReason,
    });
    if (response.status === "error") return toast.error(response.error?.message || "Adding the failure failed");
    setState(response.data ?? null);
    toast.success(`Downloads of ${item.media_item.title} will fail`);
  };

  const clearFailures = async () => {
    const response = await clearSandboxFailures();
    if (response.status === "error") return toast.error(response.error?.message || "Clearing the failures failed");
    setState(response.data ?? null);
  };

  // In order, as the database doesn't keep it
  const seasons = [...(item?.media_item.series?.seasons ?? [])]
    .sort((a, b) => a.season_number - b.season_number)
    .map((season) => ({
      ...season,
      episodes: [...season.episodes].sort((a, b) => a.episode_number - b.episode_number),
    }));

  const failures = state?.failures ?? [];

  return (
    <div className="container mx-auto max-w-7xl space-y-6 p-4">
      {/* Header */}
      <div className="flex items-start gap-3">
        <div className="rounded-xl border border-primary-dynamic/40 bg-primary-dynamic/10 p-2.5">
          <FlaskConical className="h-6 w-6 text-primary-dynamic" />
        </div>
        <div className="space-y-1">
          <div className="flex items-center gap-2">
            <h1 className="text-2xl font-bold tracking-tight">Test Sandbox</h1>
            <Badge variant="outline" className="text-xs">
              Dev build
            </Badge>
          </div>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Change a Saved Item and see how the Auto Download check reacts. You can also make downloads fail, and set a
            wait before each image download.
          </p>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-[320px_minmax(0,1fr)]">
        {/* Side panel */}
        <aside className="space-y-4 lg:sticky lg:top-20 lg:self-start">
          <Card className="gap-3">
            <CardHeader>
              <CardTitle className="text-base">Saved item</CardTitle>
              <CardDescription>Find the item to change.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <form className="relative" onSubmit={(e) => e.preventDefault()}>
                {searching && query.trim() ? (
                  <Loader2 className="absolute top-1/2 left-2.5 h-4 w-4 -translate-y-1/2 animate-spin text-muted-foreground" />
                ) : (
                  <Search className="absolute top-1/2 left-2.5 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                )}
                <Input
                  className="pl-8"
                  placeholder="Search by title"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                />
              </form>
              {query.trim() && results.length > 0 && (
                <ul className="max-h-96 space-y-1 overflow-y-auto pr-1">
                  {results.map((result) => {
                    const selected = !!item && itemName(item) === itemName(result);
                    return (
                      <li
                        key={`${result.media_item.tmdb_id}-${result.media_item.library_title}-${result.media_item.edition}`}
                      >
                        <button
                          type="button"
                          className={cn(
                            "flex w-full items-center gap-3 rounded-lg border p-1.5 text-left transition-colors",
                            selected
                              ? "border-primary-dynamic bg-primary-dynamic/10"
                              : "border-transparent hover:bg-accent"
                          )}
                          onClick={() => {
                            setItem(result);
                            setRecheck(null);
                          }}
                        >
                          <AssetImage
                            image={result.media_item}
                            imageType="item"
                            className="w-10 shrink-0"
                            frame={false}
                          />
                          <span className="min-w-0">
                            <span className="block truncate text-sm font-medium">{result.media_item.title}</span>
                            <span className="block truncate text-xs text-muted-foreground">
                              {[
                                result.media_item.year,
                                result.media_item.library_title,
                                result.media_item.edition,
                                `${result.poster_sets.length} ${result.poster_sets.length === 1 ? "set" : "sets"}`,
                              ]
                                .filter(Boolean)
                                .join(" · ")}
                            </span>
                          </span>
                        </button>
                      </li>
                    );
                  })}
                </ul>
              )}
            </CardContent>
          </Card>

          <Card className="gap-3">
            <CardHeader>
              <CardTitle className="text-base">Downloads</CardTitle>
              <CardDescription>For every item.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-1.5">
                <Label className="flex items-center gap-1.5">
                  <Clock className="h-3.5 w-3.5" />
                  Wait before each image (seconds)
                </Label>
                <div className="flex gap-2">
                  <Input type="number" min={0} value={delay} onChange={(e) => setDelay(e.target.value)} />
                  <Button variant="outline" onClick={saveDelay}>
                    Save
                  </Button>
                </div>
              </div>

              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <Label className="flex items-center gap-1.5">
                    <CircleAlert className="h-3.5 w-3.5" />
                    Made to fail
                  </Label>
                  {failures.length > 0 && (
                    <Button variant="ghost" size="sm" className="h-7 px-2 text-xs" onClick={clearFailures}>
                      Clear all
                    </Button>
                  )}
                </div>
                {failures.length === 0 ? (
                  <p className="text-sm text-muted-foreground">None</p>
                ) : (
                  <ul className="space-y-1.5">
                    {failures.map((rule, index) => (
                      <li key={index} className="rounded-md border border-red-500/30 bg-red-500/5 p-2 text-xs">
                        <span className="block font-medium">
                          {rule.title} · {rule.library_title}
                        </span>
                        <span className="block text-muted-foreground">
                          {rule.types.length > 0 ? rule.types.join(", ") : "Every image"},{" "}
                          {rule.remaining > 0
                            ? `${rule.remaining} more ${rule.remaining === 1 ? "download" : "downloads"}`
                            : "until cleared"}
                        </span>
                        {rule.reason && <span className="block text-muted-foreground italic">{rule.reason}</span>}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </CardContent>
          </Card>
        </aside>

        {/* The picked item */}
        <main className="min-w-0 space-y-6">
          {!item ? (
            <div className="flex h-72 flex-col items-center justify-center gap-2 rounded-xl border border-dashed text-center text-muted-foreground">
              <MousePointerClick className="h-8 w-8" />
              <p className="font-medium">Pick a saved item to start</p>
              <p className="text-sm">Search on the left, then change it and run the Auto Download check.</p>
            </div>
          ) : (
            <>
              {/* Item header */}
              <div className="relative overflow-hidden rounded-xl border">
                <div className="absolute inset-0 opacity-40">
                  <AssetImage
                    image={item.media_item}
                    imageType="item"
                    aspect="backdrop"
                    className="h-full w-full"
                    imageClassName="object-cover"
                    frame={false}
                  />
                </div>
                <div className="absolute inset-0 bg-gradient-to-r from-background via-background/85 to-background/40" />
                <div className="relative flex flex-col gap-4 p-4 sm:flex-row sm:items-end">
                  <AssetImage image={item.media_item} imageType="item" className="w-28 shrink-0 shadow-lg" />
                  <div className="min-w-0 flex-1 space-y-2">
                    <div>
                      <h2 className="truncate text-2xl font-bold">{item.media_item.title}</h2>
                      <p className="text-sm text-muted-foreground">
                        {[
                          item.media_item.year,
                          item.media_item.library_title,
                          item.media_item.edition,
                          `TMDB ${item.media_item.tmdb_id}`,
                        ]
                          .filter(Boolean)
                          .join(" · ")}
                      </p>
                    </div>
                    <div className="flex flex-wrap gap-1.5">
                      <Badge variant="secondary" className="capitalize">
                        {item.media_item.type}
                      </Badge>
                      <Badge variant="secondary">
                        {item.poster_sets.length} {item.poster_sets.length === 1 ? "set" : "sets"}
                      </Badge>
                      {item.media_item.series && (
                        <Badge variant="secondary">
                          {item.media_item.series.season_count}{" "}
                          {item.media_item.series.season_count === 1 ? "season" : "seasons"} ·{" "}
                          {item.media_item.series.episode_count} episodes
                        </Badge>
                      )}
                    </div>
                  </div>
                  <div className="flex flex-col items-start gap-1 sm:items-end">
                    <Button onClick={runRecheck} disabled={busy} size="lg">
                      {checking ? <Loader2 className="h-4 w-4 animate-spin" /> : <Play className="h-4 w-4" />}
                      Run the Auto Download check
                    </Button>
                    <span className="text-xs text-muted-foreground">Changed images go to the Download Queue</span>
                  </div>
                </div>
              </div>

              {/* Check results */}
              {recheck && (
                <Card className="gap-3">
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-base">
                      Check results <ResultBadge result={recheck.overall_result} />
                    </CardTitle>
                    <CardDescription>{recheck.overall_message}</CardDescription>
                  </CardHeader>
                  {(recheck.sets ?? []).length > 0 && (
                    <CardContent>
                      <ul className="divide-y rounded-lg border">
                        {(recheck.sets ?? []).map((set) => (
                          <li key={set.id} className="flex items-start gap-3 p-3">
                            <CreatorAvatar username={set.creator} className="h-8 w-8" />
                            <div className="min-w-0 flex-1">
                              <p className="truncate text-sm font-medium">
                                {set.title}{" "}
                                <span className="font-normal text-muted-foreground">
                                  #{set.id} by {set.creator}
                                </span>
                              </p>
                              <p className="text-sm text-muted-foreground">{set.reason}</p>
                            </div>
                            <ResultBadge result={set.result} />
                          </li>
                        ))}
                      </ul>
                    </CardContent>
                  )}
                </Card>
              )}

              <Tabs defaultValue="sets">
                <TabsList>
                  <TabsTrigger value="sets">Sets</TabsTrigger>
                  <TabsTrigger value="files">
                    {item.media_item.type === "movie" ? "Movie file" : "Episodes"}
                  </TabsTrigger>
                  <TabsTrigger value="fail">Make downloads fail</TabsTrigger>
                </TabsList>

                {/* Sets */}
                <TabsContent value="sets" className="space-y-4">
                  <p className="text-sm text-muted-foreground">
                    Mark an image as updated or new on MediUX, as if it changed since the last download.
                  </p>
                  {item.poster_sets.map((set) => (
                    <SetCard key={set.id} set={set} item={item} busy={busy} simulate={simulate} />
                  ))}
                </TabsContent>

                {/* Files */}
                <TabsContent value="files" className="space-y-4">
                  <p className="text-sm text-muted-foreground">
                    Change the saved files, as if the media server changed them since the last download.
                  </p>
                  {item.media_item.type === "movie" && (
                    <Card className="gap-3">
                      <CardContent className="flex flex-wrap items-center gap-3">
                        <FileVideo className="h-5 w-5 shrink-0 text-muted-foreground" />
                        <p className="min-w-0 flex-1 text-xs break-all text-muted-foreground">
                          {item.media_item.movie?.file?.path || "No file saved"}
                        </p>
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={busy}
                          onClick={() => simulate({ change: "movie_file_changed" }, "The movie's file changed")}
                        >
                          <RefreshCw className="h-3.5 w-3.5" />
                          File changed
                        </Button>
                      </CardContent>
                    </Card>
                  )}

                  {seasons.map((season) => (
                    <Card key={season.season_number} className="gap-3">
                      <CardHeader className="flex flex-row items-center justify-between gap-2">
                        <div>
                          <CardTitle className="text-base">
                            {season.season_number === 0 ? "Specials" : `Season ${season.season_number}`}
                          </CardTitle>
                          <CardDescription>{season.episodes.length} episodes</CardDescription>
                        </div>
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={busy}
                          onClick={() =>
                            simulate(
                              { change: "season_added", season_number: season.season_number },
                              `Season ${season.season_number} was added`
                            )
                          }
                        >
                          <Plus className="h-3.5 w-3.5" />
                          Season added
                        </Button>
                      </CardHeader>
                      <CardContent>
                        <ul className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
                          {season.episodes.map((episode) => (
                            <li
                              key={episode.episode_number}
                              className="flex items-center gap-2 rounded-lg border bg-muted/20 p-2"
                            >
                              <span className="rounded-md bg-muted px-1.5 py-0.5 font-mono text-xs">
                                E{String(episode.episode_number).padStart(2, "0")}
                              </span>
                              <span className="min-w-0 flex-1 truncate text-sm" title={episode.file?.path}>
                                {episode.title || `Episode ${episode.episode_number}`}
                              </span>
                              <Button
                                size="sm"
                                variant="ghost"
                                className="h-7 px-2 text-xs"
                                disabled={busy}
                                onClick={() =>
                                  simulate(
                                    {
                                      change: "episode_added",
                                      season_number: season.season_number,
                                      episode_number: episode.episode_number,
                                    },
                                    `S${season.season_number}E${episode.episode_number} was added`
                                  )
                                }
                              >
                                Added
                              </Button>
                              <Button
                                size="sm"
                                variant="ghost"
                                className="h-7 px-2 text-xs"
                                disabled={busy}
                                onClick={() =>
                                  simulate(
                                    {
                                      change: "episode_file_changed",
                                      season_number: season.season_number,
                                      episode_number: episode.episode_number,
                                    },
                                    `S${season.season_number}E${episode.episode_number}'s file changed`
                                  )
                                }
                              >
                                File changed
                              </Button>
                            </li>
                          ))}
                        </ul>
                      </CardContent>
                    </Card>
                  ))}
                </TabsContent>

                {/* Make downloads fail */}
                <TabsContent value="fail">
                  <Card className="gap-4">
                    <CardHeader>
                      <CardTitle className="text-base">Make downloads fail</CardTitle>
                      <CardDescription>
                        The item&apos;s next downloads fail, of every image type unless some are picked. Each set
                        downloaded counts as one download.
                      </CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-4">
                      <div className="flex flex-wrap gap-2">
                        {FAILURE_TYPES.map((type) => (
                          <label
                            key={type.value}
                            className={cn(
                              "flex cursor-pointer items-center gap-2 rounded-full border px-3 py-1.5 text-sm transition-colors",
                              failureTypes.includes(type.value) ? "border-red-500/50 bg-red-500/10" : "hover:bg-accent"
                            )}
                          >
                            <Checkbox
                              checked={failureTypes.includes(type.value)}
                              onCheckedChange={(checked) =>
                                setFailureTypes((prev) =>
                                  checked ? [...prev, type.value] : prev.filter((value) => value !== type.value)
                                )
                              }
                            />
                            {type.label}
                          </label>
                        ))}
                      </div>
                      <div className="grid gap-3 sm:grid-cols-[10rem_minmax(0,1fr)_auto] sm:items-end">
                        <div className="space-y-1.5">
                          <Label>Downloads that fail (0 until cleared)</Label>
                          <Input
                            type="number"
                            min={0}
                            value={failureCount}
                            onChange={(e) => setFailureCount(e.target.value)}
                          />
                        </div>
                        <div className="space-y-1.5">
                          <Label>Reason</Label>
                          <Input
                            placeholder="Sandbox: this download was made to fail"
                            value={failureReason}
                            onChange={(e) => setFailureReason(e.target.value)}
                          />
                        </div>
                        <Button variant="destructive" onClick={addFailure}>
                          Make them fail
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                </TabsContent>
              </Tabs>
            </>
          )}
        </main>
      </div>
    </div>
  );
}

// SetCard is a saved set with its images, each with buttons to change it
function SetCard({
  set,
  item,
  busy,
  simulate,
}: {
  set: DBPosterSetDetail;
  item: DBSavedItem;
  busy: boolean;
  simulate: (change: Omit<SandboxChange, "tmdb_id" | "library_title" | "edition">, label: string) => void;
}) {
  const images = sortedImages(set.images ?? []);
  const tall = images.filter((image) => !isWide(image));
  const wide = images.filter(isWide);
  const types = selectedTypesList([set.selected_types]);

  const tile = (image: ImageFile) => (
    <div key={`${image.type}-${image.id}`} className="group space-y-1.5">
      <AssetImage image={image} imageType="mediux" aspect={isWide(image) ? "titlecard" : "poster"} className="w-full" />
      <div className="min-w-0">
        <p className="truncate text-xs font-medium">{imageLabel(image)}</p>
        <p className="truncate text-[11px] text-muted-foreground">{formatDateAndTime(image.modified)}</p>
      </div>
      <div className={cn("grid gap-1", isWide(image) ? "grid-cols-2" : "grid-cols-1")}>
        <Button
          size="sm"
          variant="outline"
          className="h-7 min-w-0 gap-1 px-1.5 text-xs has-[>svg]:px-1.5"
          disabled={busy}
          onClick={() =>
            simulate(
              { change: "image_updated", image_id: image.id, image_type: image.type },
              "The image was updated on MediUX"
            )
          }
        >
          <RefreshCw className="hidden size-3 sm:block" />
          Updated
        </Button>
        <Button
          size="sm"
          variant="outline"
          className="h-7 min-w-0 gap-1 px-1.5 text-xs has-[>svg]:px-1.5"
          disabled={busy}
          onClick={() =>
            simulate(
              { change: "image_new", image_id: image.id, image_type: image.type },
              "The image was added to the set"
            )
          }
        >
          <Sparkles className="hidden size-3 sm:block" />
          New
        </Button>
      </div>
    </div>
  );

  return (
    <Card className="gap-4">
      <CardHeader className="flex flex-row items-start gap-3">
        <CreatorAvatar username={set.creator} className="h-10 w-10" />
        <div className="min-w-0 flex-1 space-y-1">
          <CardTitle className="truncate text-base">
            <Link
              href={setPageHref({
                id: set.id,
                type: set.type,
                libraryTitle: item.media_item.library_title,
                tmdbID: item.media_item.tmdb_id,
              })}
              className="hover:underline"
            >
              {set.title}
            </Link>{" "}
            <span className="font-normal text-muted-foreground">#{set.id}</span>
          </CardTitle>
          <CardDescription>
            by{" "}
            <Link href={`/creator/${encodeURIComponent(set.creator)}`} className="hover:underline">
              {set.creator}
            </Link>{" "}
            · Last downloaded {formatDateAndTime(set.last_downloaded)}
          </CardDescription>
          <div className="flex flex-wrap gap-1.5 pt-1">
            <Badge
              variant="outline"
              className={cn(set.auto_download && "border-green-500/40 bg-green-500/10 text-green-500")}
            >
              Auto Download {set.auto_download ? "on" : "off"}
            </Badge>
            {types.map((type) => (
              <Badge key={type} variant="secondary">
                {type}
              </Badge>
            ))}
            <Badge variant="secondary">{images.length} saved images</Badge>
          </div>
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        {images.length === 0 && <p className="text-sm text-muted-foreground">No saved images</p>}
        {tall.length > 0 && (
          <div className="grid grid-cols-3 gap-3 sm:grid-cols-4 md:grid-cols-5 xl:grid-cols-6">{tall.map(tile)}</div>
        )}
        {wide.length > 0 && (
          <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-4">{wide.map(tile)}</div>
        )}
      </CardContent>
    </Card>
  );
}
