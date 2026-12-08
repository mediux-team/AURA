"use client";

import { formatDateAndTime, formatTimeAgo } from "@/helper/format-date-last-updates";
import { sourceLabel } from "@/helper/format-download-source";
import { makePlural } from "@/helper/make_plural";
import { RunJob } from "@/services/jobs/run";
import { AlertTriangle, CheckCircle2, ChevronDown, Layers, Loader2, Play, XCircle } from "lucide-react";
import { toast } from "sonner";

import { useState } from "react";

import Link from "next/link";

import { AssetImage } from "@/components/shared/asset-image";
import { FavoriteRankBadge } from "@/components/shared/favorite-rank-badge";
import { formatNumber } from "@/components/statistics/format";
import { Button } from "@/components/ui/button";

import { cn } from "@/lib/cn";
import { useCollectionStore } from "@/lib/stores/global-store-collection-store";
import { useMediaStore } from "@/lib/stores/global-store-media-store";

import type { AutoDownloadItem, HomeActivity as HomeActivityEntry, HomeAutoDownload } from "@/types/home";
import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

// What a download did, as the start of its line
const KIND_LABELS: Record<HomeActivityEntry["kind"], string> = {
  download: "Downloaded",
  update: "Updated",
  reapply: "Applied again",
  saved: "Saved",
};

// A number with its word, like "3 images"
const counted = (count: number, word: string) => `${formatNumber(count)} ${makePlural(count, word)}`;

// How many of the last check's items show before Show All
const CHECKED_ITEMS_SHOWN = 4;

// What happened to an item: the reasons of its sets with the item's result, else the item's message
function checkedItemText(item: AutoDownloadItem) {
  const reasons = (item.sets ?? []).filter((set) => set.result === item.result && set.reason).map((set) => set.reason);
  return reasons.join(" · ") || item.message;
}

// One item the last check queued images for, or had a problem with
function CheckedItemRow({ item }: { item: AutoDownloadItem }) {
  const setMediaItem = useMediaStore((state) => state.setMediaItem);
  const icon =
    item.result === "error" ? (
      <XCircle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-red-400" />
    ) : item.result === "warning" ? (
      <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-400" />
    ) : (
      <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0 text-green-400" />
    );
  const title = `${item.title}${item.year ? ` (${item.year})` : ""}`;
  const text = checkedItemText(item);

  return (
    <li className="flex min-w-0 gap-2 py-1.5">
      {icon}
      <div className="flex min-w-0 flex-col">
        {item.item ? (
          <Link
            href="/media-item/"
            onClick={() => setMediaItem(item.item as MediaItem)}
            className="truncate font-medium hover:text-[var(--primary-dynamic)]"
          >
            {title}
          </Link>
        ) : (
          <span className="truncate font-medium">{title}</span>
        )}
        <span title={text} className="line-clamp-2 text-xs text-muted-foreground">
          {text}
        </span>
      </div>
    </li>
  );
}

// The last check's items that weren't skipped, the first few until Show All
function CheckedItems({ items }: { items: AutoDownloadItem[] }) {
  const [showAll, setShowAll] = useState(false);
  if (items.length === 0) return null;
  const shown = showAll ? items : items.slice(0, CHECKED_ITEMS_SHOWN);
  return (
    <div className="text-sm">
      <ul className="divide-y divide-border/60">
        {shown.map((item) => (
          <CheckedItemRow key={`${item.library_title}|${item.rating_key}`} item={item} />
        ))}
      </ul>
      {items.length > CHECKED_ITEMS_SHOWN && (
        <button
          type="button"
          onClick={() => setShowAll(!showAll)}
          className="mt-1 text-xs text-muted-foreground hover:text-foreground hover:underline"
        >
          {showAll ? "Show less" : `Show all ${formatNumber(items.length)}`}
        </button>
      )}
    </div>
  );
}

// The Auto Download job's last check, what it downloaded, and its next run
export function AutoDownloadCard({ autoDownload, onRan }: { autoDownload: HomeAutoDownload; onRan: () => void }) {
  const [starting, setStarting] = useState(false);
  const check = autoDownload.last_check;
  const running = autoDownload.running || starting;

  const runNow = async () => {
    setStarting(true);
    const response = await RunJob("auto_download");
    if (response.status === "error") {
      toast.error(response.error?.message || "Couldn't start Auto Download");
    } else {
      toast.success("Auto Download started");
    }
    setStarting(false);
    onRan();
  };

  return (
    <div className="flex flex-col gap-3 rounded-lg border bg-card p-4">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <span className="font-semibold">Auto Download</span>
          {running ? (
            <span className="inline-flex items-center gap-1 text-xs text-primary">
              <Loader2 className="h-3 w-3 animate-spin" />
              Running
            </span>
          ) : !autoDownload.enabled ? (
            <span className="text-xs text-muted-foreground">Off</span>
          ) : autoDownload.error ? (
            <span className="text-xs text-red-400">Last run failed</span>
          ) : null}
        </div>
        <Button variant="outline" size="sm" className="h-8" disabled={running} onClick={() => void runNow()}>
          <Play className="h-3.5 w-3.5" />
          Run Now
        </Button>
      </div>

      {/* The last check */}
      {check ? (
        <div className="space-y-1 text-sm">
          <div className="text-muted-foreground">Last run {formatDateAndTime(check.finished_at)}</div>
          <div>
            {counted(check.checked, "item")} checked · {formatNumber(check.queued)} with changes
          </div>
          {(check.warnings > 0 || check.errors > 0) && (
            <div className="flex items-center gap-1.5 text-amber-400">
              <AlertTriangle className="h-3.5 w-3.5" />
              {[
                check.warnings > 0 && counted(check.warnings, "warning"),
                check.errors > 0 && `${formatNumber(check.errors)} couldn't be checked`,
              ]
                .filter(Boolean)
                .join(" · ")}
            </div>
          )}
        </div>
      ) : (
        <div className="text-sm text-muted-foreground">Hasn&apos;t run yet</div>
      )}
      {autoDownload.error && <div className="text-sm text-red-400">{autoDownload.error}</div>}
      <CheckedItems items={autoDownload.items ?? []} />

      {/* What it downloaded */}
      <div className="rounded-md bg-muted/40 p-3 text-sm">
        <div className="text-xs text-muted-foreground">
          {check ? "Downloaded since the last run" : "Downloaded in the last day"}
        </div>
        <div className="mt-1">
          {counted(autoDownload.sets, "set")} updated · {counted(autoDownload.images, "image")}
          {autoDownload.images_failed > 0 && (
            <span className="text-red-400"> · {formatNumber(autoDownload.images_failed)} failed</span>
          )}
        </div>
      </div>

      <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <span>
          {autoDownload.enabled && autoDownload.next_run
            ? `Next run ${formatDateAndTime(autoDownload.next_run)}`
            : "Turned off on the Jobs page"}
        </span>
        <Link href="/jobs" className="shrink-0 hover:text-foreground hover:underline">
          Jobs
        </Link>
      </div>
    </div>
  );
}

// One download, with its item's poster
function ActivityRow({ entry }: { entry: HomeActivityEntry }) {
  const { setMediaItem } = useMediaStore();
  const { setCollectionItem } = useCollectionStore();
  const item = entry.item;
  const collection = entry.collection;
  const href = item ? "/media-item/" : collection ? "/collection-item/" : undefined;
  const details = [item?.year ? String(item.year) : "", entry.library_title].filter(Boolean).join(" · ");

  const poster = (
    <div className="w-10 shrink-0 overflow-hidden rounded-md bg-secondary/40 sm:w-12">
      {item ? (
        <AssetImage image={item as MediaItem} imageType="item" frame={false} className="w-full" />
      ) : collection ? (
        <AssetImage image={collection} imageType="collection" frame={false} className="w-full" />
      ) : (
        <div className="flex aspect-[2/3] items-center justify-center text-muted-foreground">
          <Layers className="h-4 w-4" />
        </div>
      )}
    </div>
  );

  const title = <span className="min-w-0 truncate font-medium">{entry.title}</span>;

  return (
    <li className="flex items-center gap-3 py-2.5">
      {href ? (
        <Link
          href={href}
          onClick={() => {
            if (item) setMediaItem(item as MediaItem);
            else if (collection) setCollectionItem(collection);
          }}
          className="shrink-0"
        >
          {poster}
        </Link>
      ) : (
        poster
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 text-sm">
        <div className="flex min-w-0 items-baseline gap-2">
          {href ? (
            <Link
              href={href}
              onClick={() => {
                if (item) setMediaItem(item as MediaItem);
                else if (collection) setCollectionItem(collection);
              }}
              className="min-w-0 truncate hover:text-[var(--primary-dynamic)]"
            >
              {title}
            </Link>
          ) : (
            title
          )}
          {details && <span className="hidden shrink-0 text-xs text-muted-foreground sm:inline">{details}</span>}
        </div>
        <div className="truncate text-xs text-muted-foreground">
          {KIND_LABELS[entry.kind] ?? entry.kind} {entry.set_title || "a set"}
          {entry.set_creator && (
            <>
              {" by "}
              <Link href={`/creator/${entry.set_creator}`} className="hover:text-foreground hover:underline">
                {entry.set_creator}
              </Link>
              <FavoriteRankBadge username={entry.set_creator} className="ml-1 align-[1px]" />
            </>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
          <span>{sourceLabel(entry.source)}</span>
          <span>·</span>
          <span title={formatDateAndTime(entry.created_at)}>{formatTimeAgo(entry.created_at)}</span>
        </div>
      </div>
      <div className="shrink-0 text-right text-xs tabular-nums">
        {entry.kind !== "saved" && <div>{counted(entry.images, "image")}</div>}
        {entry.images_failed > 0 && <div className="text-red-400">{formatNumber(entry.images_failed)} failed</div>}
      </div>
    </li>
  );
}

// The word for a group's items, by their type
const GROUP_NOUNS: Record<string, string> = {
  movie: "movie",
  show: "show",
  collection: "collection",
};

// A burst of downloads from one source, its downloads listed when opened
function ActivityGroupRow({ entry }: { entry: HomeActivityEntry }) {
  const [open, setOpen] = useState(false);
  const group = entry.group!;
  const more = group.count - group.entries.length;

  return (
    <li className="py-2.5">
      <button type="button" onClick={() => setOpen(!open)} className="flex w-full items-center gap-3 text-left">
        <div className="flex aspect-[2/3] w-10 shrink-0 items-center justify-center rounded-md bg-secondary/40 text-muted-foreground sm:w-12">
          <Layers className="h-4 w-4" />
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-0.5 text-sm">
          <div className="flex min-w-0 items-baseline gap-2">
            <span className="min-w-0 truncate font-medium">{sourceLabel(entry.source)}</span>
            {entry.library_title && (
              <span className="hidden shrink-0 text-xs text-muted-foreground sm:inline">{entry.library_title}</span>
            )}
          </div>
          <div className="truncate text-xs text-muted-foreground">
            {KIND_LABELS[entry.kind] ?? entry.kind} sets for {counted(group.count, GROUP_NOUNS[entry.type] ?? "item")}
          </div>
          <div className="flex items-center gap-1 text-xs text-muted-foreground">
            <span title={formatDateAndTime(entry.created_at)}>{formatTimeAgo(entry.created_at)}</span>
            <span>·</span>
            <span>{open ? "Hide" : "Show"}</span>
            <ChevronDown className={cn("h-3.5 w-3.5 transition-transform", open && "rotate-180")} />
          </div>
        </div>
        <div className="shrink-0 text-right text-xs tabular-nums">
          {entry.kind !== "saved" && <div>{counted(entry.images, "image")}</div>}
          {entry.images_failed > 0 && <div className="text-red-400">{formatNumber(entry.images_failed)} failed</div>}
        </div>
      </button>
      {open && (
        <div className="mt-2 ml-5 border-l pl-3 sm:ml-6">
          <ul className="divide-y divide-border/60">
            {group.entries.map((child, index) => (
              <ActivityRow key={`${child.created_at}-${child.set_id}-${child.library_title}-${index}`} entry={child} />
            ))}
          </ul>
          {more > 0 && <p className="pt-2 text-xs text-muted-foreground">And {formatNumber(more)} more</p>}
        </div>
      )}
    </li>
  );
}

// The newest downloads, newest first
export function HomeActivityList({ activity }: { activity: HomeActivityEntry[] }) {
  if (activity.length === 0) {
    return <p className="text-sm text-muted-foreground">Nothing has been downloaded yet.</p>;
  }
  return (
    <ul className="divide-y divide-border/60">
      {activity.map((entry, index) =>
        entry.group ? (
          <ActivityGroupRow key={`${entry.created_at}-${entry.source}-group-${index}`} entry={entry} />
        ) : (
          <ActivityRow key={`${entry.created_at}-${entry.set_id}-${entry.library_title}-${index}`} entry={entry} />
        )
      )}
    </ul>
  );
}
