"use client";

import { TriangleAlert } from "lucide-react";

import ReactMarkdown from "react-markdown";

import {
  CHANGELOG_KINDS,
  type ChangelogGroup,
  type ChangelogKind,
  type ChangelogVersion,
  countKinds,
} from "@/lib/changelog";
import { cn } from "@/lib/cn";

// The colour of each kind of change
export const KIND_STYLES: Record<ChangelogKind, string> = {
  breaking: "bg-red-500/15 text-red-400 ring-red-500/30",
  added: "bg-emerald-500/15 text-emerald-400 ring-emerald-500/30",
  updated: "bg-violet-500/15 text-violet-300 ring-violet-500/30",
  fixed: "bg-amber-500/15 text-amber-400 ring-amber-500/30",
  removed: "bg-orange-500/15 text-orange-400 ring-orange-500/30",
  tweaks: "bg-sky-500/15 text-sky-400 ring-sky-500/30",
  other: "bg-muted text-muted-foreground ring-border",
};

// A label for a kind of change, with how many there are
function KindPill({ kind, label, count }: { kind: ChangelogKind; label: string; count?: number }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-semibold tracking-wide uppercase ring-1 ring-inset",
        KIND_STYLES[kind]
      )}
    >
      {label}
      {count !== undefined && <span className="tabular-nums opacity-80">{count}</span>}
    </span>
  );
}

// A version's changes in a few words, like "12 added · 8 fixed"
export function VersionSummary({ version, className }: { version: ChangelogVersion; className?: string }) {
  const counts = countKinds(version);
  const parts = CHANGELOG_KINDS.filter(({ kind }) => kind !== "breaking" && counts[kind]).map(
    ({ kind, label }) => `${counts[kind]} ${label === "UI Tweaks" ? "UI tweaks" : label.toLowerCase()}`
  );
  if (counts.other) parts.push(`${counts.other} other`);
  return <span className={cn("text-xs text-muted-foreground", className)}>{parts.join(" · ")}</span>;
}

// One change, which can have links, code and a list under it
function ChangeItem({ children }: { children: string }) {
  return (
    <li className="relative pl-4 text-sm leading-relaxed text-foreground/90 before:absolute before:top-[0.6em] before:left-0.5 before:h-1.5 before:w-1.5 before:rounded-full before:bg-muted-foreground/50">
      <ReactMarkdown
        components={{
          p: ({ node: _node, ...props }) => <p className="[&:not(:first-child)]:mt-2" {...props} />,
          a: ({ node: _node, ...props }) => (
            <a
              target="_blank"
              rel="noopener noreferrer"
              className="text-primary underline underline-offset-2 hover:brightness-120"
              {...props}
            />
          ),
          code: ({ node: _node, ...props }) => (
            <code className="rounded bg-muted px-1 py-0.5 font-mono text-[0.85em]" {...props} />
          ),
          ul: ({ node: _node, ...props }) => (
            <ul className="mt-1.5 ml-4 list-disc space-y-1 text-muted-foreground" {...props} />
          ),
        }}
      >
        {children}
      </ReactMarkdown>
    </li>
  );
}

function GroupChanges({ group }: { group: ChangelogGroup }) {
  const label = CHANGELOG_KINDS.find(({ kind }) => kind === group.kind)?.label ?? group.title;
  const list = (
    <ul className="mt-2 space-y-1.5">
      {group.items.map((item, i) => (
        <ChangeItem key={i}>{item}</ChangeItem>
      ))}
    </ul>
  );

  // Breaking changes stand out, as they may need something done
  if (group.kind === "breaking") {
    return (
      <div className="rounded-lg border border-red-500/30 bg-red-500/[0.07] p-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-red-400">
          <TriangleAlert className="h-4 w-4" />
          Breaking changes
        </div>
        {list}
      </div>
    );
  }
  return (
    <div>
      {label && <KindPill kind={group.kind} label={label} count={group.items.length} />}
      {list}
    </div>
  );
}

// The changes of a version, breaking ones first
export function VersionChanges({ version, className }: { version: ChangelogVersion; className?: string }) {
  const groups = [...version.groups].sort((a, b) => Number(b.kind === "breaking") - Number(a.kind === "breaking"));
  return (
    <div className={cn("space-y-4", className)}>
      {groups.map((group, i) => (
        <GroupChanges key={`${group.title}-${i}`} group={group} />
      ))}
    </div>
  );
}

// A small label beside a version, like Latest or Installed
export function VersionChip({
  tone,
  children,
}: {
  tone: "latest" | "installed" | "breaking";
  children: React.ReactNode;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-semibold ring-1 ring-inset",
        tone === "latest" && "bg-primary/15 text-primary ring-primary/40",
        tone === "installed" && "bg-emerald-500/15 text-emerald-400 ring-emerald-500/30",
        tone === "breaking" && "bg-red-500/15 text-red-400 ring-red-500/30"
      )}
    >
      {children}
    </span>
  );
}
