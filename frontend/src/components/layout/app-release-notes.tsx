"use client";

import { Sparkles } from "lucide-react";

import { useMemo } from "react";

import Link from "next/link";

import { VersionChanges, VersionChip } from "@/components/shared/changelog-view";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

import { countKinds, normalizeVersion, parseChangelog } from "@/lib/changelog";

const funLabels = [
  "🎉 Awesome!",
  "🌟 Fantastic!",
  "🚀 Super!",
  "💡 Brilliant!",
  "✅ Excellent!",
  "✨ Wonderful!",
  "🏆 Splendid!",
  "🎊 Yay!",
  "👍 Right on!",
  "💃 Fab!",
  "👏 Great!",
  "😎 Nice!",
  "🍬 Sweet!",
  "🆒 Cool!",
  "🧩 Neat!",
  "🔔 All set!",
  "🏁 Let’s go!",
  "👌 Got it!",
  "🙏 Thanks!",
  "🥂 Cheers!",
];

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

// The changes since aura was last opened, shown once after an update
export function ReleaseNotesDialog({
  open,
  onOpenChange,
  changelog,
  version,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  changelog: string;
  version: string;
}) {
  // Pick a random label each time the dialog is rendered
  const randomLabel = useMemo(() => funLabels[Math.floor(Math.random() * funLabels.length)], []);
  const versions = useMemo(() => parseChangelog(changelog), [changelog]);
  const breaking = versions.some((v) => countKinds(v).breaking);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
        <DialogHeader className="border-b border-border/60 px-5 pt-5 pb-4 text-left">
          <DialogTitle className="flex items-center gap-2 text-xl font-semibold">
            <Sparkles className="h-5 w-5 text-primary" />
            What&apos;s new
          </DialogTitle>
          <DialogDescription>
            {versions.length > 1
              ? `${versions.length} updates since you last opened aura, up to ${version}.`
              : `aura was updated to ${version}.`}
            {breaking && " Some changes are breaking, so check those first."}
          </DialogDescription>
        </DialogHeader>

        <div className="min-h-0 flex-1 space-y-6 overflow-y-auto px-5 py-4">
          {versions.map((v) => (
            <section key={v.version}>
              <div className="mb-3 flex flex-wrap items-center gap-2">
                <h3 className="text-base font-semibold tabular-nums">{v.version}</h3>
                {v.date && <span className="text-xs text-muted-foreground">{formatDate(v.date)}</span>}
                {normalizeVersion(v.version) === normalizeVersion(version) && (
                  <VersionChip tone="installed">Installed</VersionChip>
                )}
              </div>
              <VersionChanges version={v} />
            </section>
          ))}
        </div>

        <div className="flex items-center justify-between gap-2 border-t border-border/60 px-5 py-3">
          <Button asChild variant="ghost" size="sm" className="text-muted-foreground">
            <Link
              href={`/change-log?currentVersion=${encodeURIComponent(version)}`}
              onClick={() => onOpenChange(false)}
            >
              Full change log
            </Link>
          </Button>
          <DialogClose asChild>
            <Button className="cursor-pointer px-5">{randomLabel}</Button>
          </DialogClose>
        </div>
      </DialogContent>
    </Dialog>
  );
}
