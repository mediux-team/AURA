"use client";

import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { ChevronDown, ChevronsDownUp, ChevronsUpDown, ExternalLink, Search, X } from "lucide-react";

import { Suspense, useCallback, useEffect, useMemo, useState } from "react";

import { useSearchParams } from "next/navigation";

import { KIND_STYLES, VersionChanges, VersionChip, VersionSummary } from "@/components/shared/changelog-view";
import { PopoverHelp } from "@/components/shared/popover-help";
import { Button } from "@/components/ui/button";

import { BUILD_COMMIT_DIRTY, BUILD_COMMIT_SHORT, BUILD_COMMIT_URL, BUILD_INFO, IS_DEV_BUILD } from "@/lib/build-info";
import {
  CHANGELOG_KINDS,
  type ChangelogKind,
  compareVersions,
  countKinds,
  filterVersion,
  normalizeVersion,
  parseChangelog,
} from "@/lib/changelog";
import { cn } from "@/lib/cn";

const GITHUB_CHANGELOG_URL = "https://raw.githubusercontent.com/mediux-team/AURA/master/frontend/public/CHANGELOG.md";
const GITHUB_RELEASES_URL = "https://github.com/mediux-team/aura/releases";

export default function Changelog() {
  return (
    <Suspense fallback={<div className="p-6 text-sm text-muted-foreground">Loading the change log...</div>}>
      <ChangelogContent />
    </Suspense>
  );
}

// A changelog date, like Nov 14, 2026
const formatDate = (date: string | null) =>
  date
    ? new Date(`${date}T00:00:00Z`).toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
        year: "numeric",
        timeZone: "UTC",
      })
    : "";

const versionID = (version: string) => `v${normalizeVersion(version)}`;

function ChangelogContent() {
  const searchParams = useSearchParams();
  const updates = searchParams.get("updates") === "true";
  const currentVersion = searchParams.get("currentVersion") || BUILD_INFO.version;
  const latestVersionParam = searchParams.get("latestVersion");

  const [content, setContent] = useState<string | null>(null);
  const [loadError, setLoadError] = useState("");

  // The newest change log is on GitHub when there's an update, otherwise this version's own
  useEffect(() => {
    const load = async () => {
      for (const url of updates ? [GITHUB_CHANGELOG_URL, "/CHANGELOG.md"] : ["/CHANGELOG.md"]) {
        try {
          const res = await fetch(url, { cache: "no-store" });
          if (!res.ok) throw new Error(`HTTP ${res.status}`);
          setContent(await res.text());
          setLoadError("");
          return;
        } catch {
          // Try the next one
        }
      }
      setLoadError("The change log couldn't be loaded.");
    };
    void load();
  }, [updates]);

  const versions = useMemo(() => parseChangelog(content ?? ""), [content]);
  const latest = versions[0]?.version;
  const installed = versions.find((v) => normalizeVersion(v.version) === normalizeVersion(currentVersion))?.version;
  const newer = useMemo(
    () => (updates ? versions.filter((v) => compareVersions(v.version, currentVersion) > 0) : []),
    [updates, versions, currentVersion]
  );

  // Search and the kinds of changes to show
  const [query, setQuery] = useState("");
  const [kinds, setKinds] = useState<ChangelogKind[]>([]);
  const filtering = !!query.trim() || kinds.length > 0;
  const shown = useMemo(
    () => versions.map((v) => filterVersion(v, query, kinds)).filter((v) => !filtering || v.groups.length > 0),
    [versions, query, kinds, filtering]
  );
  const shownVersions = new Set(shown.map((v) => v.version));
  const matchCount = shown.reduce((n, v) => n + v.groups.reduce((m, g) => m + g.items.length, 0), 0);
  const totals = useMemo(() => {
    const all: Partial<Record<ChangelogKind, number>> = {};
    for (const v of versions)
      for (const [kind, n] of Object.entries(countKinds(v)))
        all[kind as ChangelogKind] = (all[kind as ChangelogKind] ?? 0) + (n ?? 0);
    return all;
  }, [versions]);

  // The latest, the installed one and any newer ones start open
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  useEffect(() => {
    if (versions.length === 0) return;
    setExpanded(new Set([latest, installed, ...newer.map((v) => v.version)].filter((v): v is string => !!v)));
  }, [versions, latest, installed, newer]);
  const isOpen = (version: string) => filtering || expanded.has(version);
  const toggle = (version: string) =>
    setExpanded((previous) => {
      const next = new Set(previous);
      if (next.has(version)) next.delete(version);
      else next.add(version);
      return next;
    });
  const allOpen = versions.length > 0 && versions.every((v) => expanded.has(v.version));

  // Opens a version and scrolls to it
  const jumpTo = useCallback((version: string) => {
    setExpanded((previous) => new Set(previous).add(version));
    requestAnimationFrame(() =>
      document.getElementById(versionID(version))?.scrollIntoView({ behavior: "smooth", block: "start" })
    );
  }, []);

  return (
    <div className="mx-auto w-full max-w-6xl px-4 py-4 sm:px-6">
      {/* Header */}
      <div className="mb-4">
        <h1 className="text-2xl font-semibold">Change Log</h1>
        <BuildLine />
      </div>

      {/* The versions since this one, when there's an update */}
      {updates && newer.length > 0 && (
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-500/30 bg-amber-500/[0.07] px-4 py-3">
          <div className="min-w-0">
            <p className="font-semibold text-amber-300">
              {newer.length} new {newer.length === 1 ? "version" : "versions"} since {currentVersion}
            </p>
            <p className="text-xs text-muted-foreground">
              The latest is {latestVersionParam || latest}. Update your aura image to get{" "}
              {newer.length === 1 ? "it" : "them"}, the changes are open below.
            </p>
          </div>
          <Button asChild variant="outline" size="sm" className="shrink-0">
            <a href={GITHUB_RELEASES_URL} target="_blank" rel="noopener noreferrer">
              Releases on GitHub
              <ExternalLink className="h-3.5 w-3.5" />
            </a>
          </Button>
        </div>
      )}

      <div className="lg:grid lg:grid-cols-[180px_minmax(0,1fr)] lg:gap-8">
        {/* Every version, to jump to one */}
        <aside className="hidden lg:block">
          <nav
            aria-label="Versions"
            className="sticky top-[calc(var(--navbar-height)+1rem)] max-h-[calc(100dvh-var(--navbar-height)-2rem)] overflow-y-auto pr-1"
          >
            <p className="mb-2 px-2 text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
              Versions
            </p>
            <ul className="space-y-0.5">
              {versions.map((v) => {
                const hidden = filtering && !shownVersions.has(v.version);
                return (
                  <li key={v.version}>
                    <button
                      type="button"
                      onClick={() => jumpTo(v.version)}
                      disabled={hidden}
                      className={cn(
                        "flex w-full cursor-pointer items-center justify-between gap-2 rounded-md px-2 py-1 text-left text-sm transition-colors hover:bg-muted/60",
                        v.version === installed ? "text-foreground" : "text-muted-foreground hover:text-foreground",
                        hidden && "cursor-default opacity-30 hover:bg-transparent"
                      )}
                    >
                      <span className="font-medium tabular-nums">{v.version}</span>
                      {v.version === latest ? (
                        <span className="text-[10px] font-semibold text-primary">Latest</span>
                      ) : v.version === installed ? (
                        <span className="h-1.5 w-1.5 rounded-full bg-emerald-400" title="Installed" />
                      ) : null}
                    </button>
                  </li>
                );
              })}
            </ul>
          </nav>
        </aside>

        <div className="min-w-0 space-y-3">
          {/* Search, kinds of changes, and open or close every version */}
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div className="relative min-w-0 flex-1">
              <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Search the changes, or a version"
                aria-label="Search the change log"
                className="h-9 w-full rounded-lg border border-border/70 bg-white/[0.03] pr-8 pl-9 text-sm outline-none placeholder:text-muted-foreground focus:border-primary/70 focus:ring-2 focus:ring-primary/20 [&::-webkit-search-cancel-button]:hidden"
              />
              {query && (
                <button
                  type="button"
                  onClick={() => setQuery("")}
                  aria-label="Clear the search"
                  className="absolute top-1/2 right-2 -translate-y-1/2 cursor-pointer rounded p-0.5 text-muted-foreground hover:text-foreground"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              )}
            </div>
            <Button
              variant="outline"
              size="sm"
              className="h-9 shrink-0 cursor-pointer"
              disabled={filtering}
              onClick={() => setExpanded(allOpen ? new Set() : new Set(versions.map((v) => v.version)))}
            >
              {allOpen ? <ChevronsDownUp className="h-4 w-4" /> : <ChevronsUpDown className="h-4 w-4" />}
              {allOpen ? "Close all" : "Open all"}
            </Button>
          </div>
          <div className="flex flex-wrap items-center gap-1.5">
            {CHANGELOG_KINDS.filter(({ kind }) => totals[kind]).map(({ kind, label }) => {
              const active = kinds.includes(kind);
              return (
                <button
                  key={kind}
                  type="button"
                  aria-pressed={active}
                  onClick={() => setKinds(active ? kinds.filter((k) => k !== kind) : [...kinds, kind])}
                  className={cn(
                    "inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-full px-2.5 text-xs font-medium ring-1 ring-inset transition-colors",
                    active
                      ? KIND_STYLES[kind]
                      : "text-muted-foreground ring-border hover:bg-muted/60 hover:text-foreground"
                  )}
                >
                  {label}
                  <span className="tabular-nums opacity-70">{totals[kind]}</span>
                </button>
              );
            })}
            {filtering && (
              <span className="ml-1 text-xs text-muted-foreground">
                {matchCount === 0
                  ? "No changes match"
                  : `${matchCount} ${matchCount === 1 ? "change" : "changes"} in ${shown.length} ${shown.length === 1 ? "version" : "versions"}`}
                {" · "}
                <button
                  type="button"
                  onClick={() => {
                    setQuery("");
                    setKinds([]);
                  }}
                  className="cursor-pointer font-medium text-primary hover:underline"
                >
                  Clear
                </button>
              </span>
            )}
          </div>

          {/* The versions, newest first */}
          {loadError && <p className="py-8 text-center text-sm text-muted-foreground">{loadError}</p>}
          {content === null && !loadError && (
            <div className="space-y-2" aria-label="Loading the change log">
              {Array.from({ length: 4 }, (_, i) => (
                <div key={i} className="h-16 animate-pulse rounded-xl border border-border/60 bg-card/40" />
              ))}
            </div>
          )}
          {shown.map((v) => {
            const open = isOpen(v.version);
            const breaking = countKinds(v).breaking;
            return (
              <section
                key={v.version}
                id={versionID(v.version)}
                className={cn(
                  "scroll-mt-[calc(var(--navbar-height)+1rem)] rounded-xl border bg-card/40 transition-colors",
                  v.version === installed ? "border-emerald-500/30" : "border-border/60"
                )}
              >
                <button
                  type="button"
                  onClick={() => !filtering && toggle(v.version)}
                  aria-expanded={open}
                  className={cn(
                    "flex w-full items-center gap-3 px-4 py-3 text-left",
                    !filtering && "cursor-pointer hover:bg-muted/30",
                    open ? "rounded-t-xl" : "rounded-xl"
                  )}
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      <h2 className="text-base font-semibold tabular-nums">{v.version}</h2>
                      {v.date && <span className="text-xs text-muted-foreground">{formatDate(v.date)}</span>}
                      {v.version === latest && <VersionChip tone="latest">Latest</VersionChip>}
                      {v.version === installed && <VersionChip tone="installed">Installed</VersionChip>}
                      {!!breaking && <VersionChip tone="breaking">Breaking</VersionChip>}
                    </div>
                    {!open && <VersionSummary version={v} className="mt-0.5 block" />}
                  </div>
                  {!filtering && (
                    <ChevronDown
                      className={cn(
                        "h-4 w-4 shrink-0 text-muted-foreground transition-transform",
                        open && "rotate-180"
                      )}
                    />
                  )}
                </button>
                {open && <VersionChanges version={v} className="border-t border-border/60 px-4 py-4" />}
              </section>
            );
          })}
        </div>
      </div>
    </div>
  );
}

// The build details in one line, to check this is an official image
function BuildLine() {
  const builtAt = BUILD_INFO.buildDate ? new Date(BUILD_INFO.buildDate) : null;
  const parts: React.ReactNode[] = [<span key="version">{BUILD_INFO.version}</span>];
  if (BUILD_INFO.commit) {
    if (BUILD_INFO.buildNumber) parts.push(<span key="build">Build {BUILD_INFO.buildNumber}</span>);
    if (BUILD_COMMIT_SHORT)
      parts.push(
        <a
          key="commit"
          href={BUILD_COMMIT_URL}
          target="_blank"
          rel="noopener noreferrer"
          title={BUILD_INFO.commit}
          className="font-mono underline underline-offset-2 hover:text-foreground"
        >
          {BUILD_COMMIT_SHORT}
          {BUILD_COMMIT_DIRTY && "*"}
        </a>
      );
    if (builtAt) parts.push(<span key="built">Built {formatDateAndTime(builtAt) || BUILD_INFO.buildDate}</span>);
  } else {
    parts.push(<span key="kind">{IS_DEV_BUILD ? "Development build" : "No build details"}</span>);
  }

  return (
    <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
      {parts.map((part, i) => (
        <span key={i} className="flex items-center gap-2">
          {i > 0 && <span aria-hidden>·</span>}
          {part}
        </span>
      ))}
      <PopoverHelp ariaLabel="About the build details">
        <p>
          Official images from ghcr.io/mediux-team/aura and docker.io/mediux/aura show a build number and a commit from
          the mediux-team/aura repository on GitHub.
        </p>
        {BUILD_COMMIT_DIRTY && (
          <p className="mt-2 text-muted-foreground">The * means this build had changes that weren&apos;t committed.</p>
        )}
      </PopoverHelp>
    </div>
  );
}
