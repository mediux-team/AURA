"use client";

import { formatDateAndTime, formatTimeAgo } from "@/helper/format-date-last-updates";
import { AlertTriangle, Check, CheckCircle2, ChevronDown, ChevronRight, Copy, Download, XCircle } from "lucide-react";
import { toast } from "sonner";

import { type CSSProperties, useState } from "react";

import { Button } from "@/components/ui/button";

import { cn } from "@/lib/cn";

import type { LogAction, LogData } from "@/types/api/api-response";

export type ActionsPaths = Record<string, { label: string; section: string }>;
type EntryStatus = "success" | "warn" | "error";

// --- What an entry is, the same rules as aura uses for the kind filters ---

const routeActionKey = (method?: string, path?: string) => {
  const m = (method || "").trim().toUpperCase();
  const p = (path || "").trim();
  return m && p ? `${m}:${p}` : p;
};

// logEntryKey is what makes an entry different from the others, the same every time it's loaded
const logEntryKey = (log: LogData) =>
  [log.timestamp, log.message, log.route?.method, log.route?.path, log.elapsed_us].join("|");

// logEntryKeys are the entries' keys, so new entries can be added above them without the others changing.
// The log file keeps times to the second, so entries that are otherwise the same are numbered from the oldest.
export const logEntryKeys = (entries: LogData[]) => {
  const seen = new Map<string, number>();
  const keys = new Array<string>(entries.length);
  for (let i = entries.length - 1; i >= 0; i--) {
    const key = logEntryKey(entries[i]);
    const n = seen.get(key) ?? 0;
    seen.set(key, n + 1);
    keys[i] = n === 0 ? key : `${key}#${n}`;
  }
  return keys;
};

// countSteps counts the steps with errors and with warnings
const countSteps = (actions: LogAction[] | undefined): { errors: number; warnings: number } => {
  let errors = 0;
  let warnings = 0;
  for (const action of actions ?? []) {
    if (action.status === "error") errors++;
    else if (action.status === "warn") warnings++;
    const sub = countSteps(action.sub_actions);
    errors += sub.errors;
    warnings += sub.warnings;
  }
  return { errors, warnings };
};

export const logEntryStatus = (log: LogData): EntryStatus => {
  const { errors, warnings } = countSteps(log.actions);
  if (log.status === "error" || log.level === "error" || errors > 0) return "error";
  if (log.status === "warn" || warnings > 0) return "warn";
  return "success";
};

export const logEntryTitle = (log: LogData, paths: ActionsPaths) => {
  if (log.route?.path) {
    const key = log.route.action || routeActionKey(log.route.method, log.route.path);
    return (paths[key] || paths[log.route.path])?.label || key || log.route.path;
  }
  return log.message || log.actions?.[0]?.name || "Background Task";
};

const titleCase = (text: string) => text.toLowerCase().replace(/(^|\s)\S/g, (c) => c.toUpperCase());

export const logEntrySection = (log: LogData, paths: ActionsPaths) => {
  if (!log.route?.path) return log.parent_run_id ? "Item" : "Task";
  const key = log.route.action || routeActionKey(log.route.method, log.route.path);
  const section = (paths[key] || paths[log.route.path])?.section;
  return section ? titleCase(section.replace(/_/g, " ")) : "Request";
};

// --- Formatting ---

export const formatElapsed = (us: number) => {
  if (us < 1000) return `${us} µs`;
  if (us < 1_000_000) return `${(us / 1000).toFixed(us < 10_000 ? 1 : 0)} ms`;
  return `${(us / 1_000_000).toFixed(2)} s`;
};

const formatBytes = (bytes: number) => {
  if (!bytes) return "0 B";
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.min(sizes.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  return `${parseFloat((bytes / Math.pow(1024, i)).toFixed(1))} ${sizes[i]}`;
};

const METHOD_COLORS: Record<string, string> = {
  GET: "bg-sky-500/15 text-sky-400",
  POST: "bg-emerald-500/15 text-emerald-400",
  PATCH: "bg-amber-500/15 text-amber-400",
  PUT: "bg-amber-500/15 text-amber-400",
  DELETE: "bg-red-500/15 text-red-400",
};

const MethodTag: React.FC<{ method: string }> = ({ method }) => (
  <span
    className={cn(
      "inline-flex h-5 shrink-0 items-center rounded px-1.5 font-mono text-[10px] font-semibold",
      METHOD_COLORS[method.toUpperCase()] ?? "bg-muted text-muted-foreground"
    )}
  >
    {method.toUpperCase()}
  </span>
);

const StatusIcon: React.FC<{ status: EntryStatus; className?: string }> = ({ status, className }) =>
  status === "error" ? (
    <XCircle className={cn("h-4 w-4 shrink-0 text-red-500", className)} aria-label="Error" />
  ) : status === "warn" ? (
    <AlertTriangle className={cn("h-4 w-4 shrink-0 text-amber-500", className)} aria-label="Warning" />
  ) : (
    <CheckCircle2 className={cn("h-4 w-4 shrink-0 text-emerald-500", className)} aria-label="Success" />
  );

const LEVEL_COLORS: Record<string, string> = {
  error: "text-red-400",
  warn: "text-amber-400",
  info: "text-sky-400",
  debug: "text-emerald-400",
  trace: "text-purple-400",
};

// --- The row ---

interface LogEntryRowProps {
  log: LogData;
  paths: ActionsPaths;
  open: boolean;
  onToggle: () => void;
  now: number; // So every row's time ago moves on together
  fresh?: boolean; // Just showed up from the live updates
}

export function LogEntryRow({ log, paths, open, onToggle, now, fresh }: LogEntryRowProps) {
  const status = logEntryStatus(log);
  const title = logEntryTitle(log, paths);
  const section = logEntrySection(log, paths);
  const { errors, warnings } = countSteps(log.actions);
  const ago = log.timestamp ? formatTimeAgo(log.timestamp, now) : "";
  const fullDate = formatDateAndTime(log.timestamp);

  const items = log.items ?? {};
  const itemCount = Object.values(items).reduce((sum, count) => sum + count, 0);

  const counts = (
    <>
      {itemCount > 0 && (
        <span>
          {itemCount} {itemCount === 1 ? "item" : "items"}
          {items.error > 0 && <span className="text-red-400"> · {items.error} failed</span>}
          {items.warn > 0 && <span className="text-amber-400"> · {items.warn} warned</span>}
        </span>
      )}
      {errors > 0 && (
        <span className="text-red-400">
          {errors} {errors === 1 ? "error" : "errors"}
        </span>
      )}
      {warnings > 0 && (
        <span className="text-amber-400">
          {warnings} {warnings === 1 ? "warning" : "warnings"}
        </span>
      )}
    </>
  );

  return (
    <div
      className={cn(
        "overflow-hidden rounded-xl border transition-colors duration-700",
        status === "error" ? "border-red-500/40" : "border-border/60",
        fresh
          ? "animate-in fade-in slide-in-from-top-1 bg-primary/10"
          : open
            ? "bg-card"
            : "bg-card/40 hover:bg-card/80"
      )}
    >
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={open}
        className="flex w-full items-center gap-3 px-3 py-2.5 text-left"
      >
        <StatusIcon status={status} />
        <div className="min-w-0 flex-1">
          {/* The method goes after the title, so every title starts in the same place */}
          <div className="flex min-w-0 items-center gap-2">
            <span className="truncate text-sm font-medium">{title}</span>
            {log.route?.method && <MethodTag method={log.route.method} />}
            <span className="hidden shrink-0 rounded-full bg-muted px-2 py-0.5 text-[10px] font-medium text-muted-foreground sm:inline-flex">
              {section}
            </span>
          </div>
          {/* On phones the details go under the title */}
          <div className="mt-0.5 flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground tabular-nums sm:hidden">
            <span title={fullDate}>{ago}</span>
            {log.elapsed_us !== undefined && <span>· {formatElapsed(log.elapsed_us)}</span>}
            {counts}
          </div>
        </div>
        <div className="hidden items-center gap-3 text-xs text-muted-foreground tabular-nums sm:flex">
          {counts}
          {log.elapsed_us !== undefined && <span className="w-16 text-right">{formatElapsed(log.elapsed_us)}</span>}
          <span className="w-16 text-right" title={fullDate}>
            {ago}
          </span>
        </div>
        <ChevronDown
          className={cn("h-4 w-4 shrink-0 text-muted-foreground transition-transform", open && "rotate-180")}
        />
      </button>

      {open && <LogEntryDetail log={log} title={title} status={status} />}
    </div>
  );
}

// --- The detail of an opened entry ---

interface Step {
  action: LogAction;
  depth: number;
  path: string;
  parentName: string;
}

// flattenSteps lists every step in order, with how deep it is and the step it's in
const flattenSteps = (actions: LogAction[] | undefined, depth = 0, parent = "", parentName = ""): Step[] =>
  (actions ?? []).flatMap((action, i) => {
    const path = `${parent}${i}.`;
    return [{ action, depth, path, parentName }, ...flattenSteps(action.sub_actions, depth + 1, path, action.name)];
  });

// shortStepName is the name shown on phones, without what the step it's in already says,
// like "Fetching Items: Movies" for "Plex: Fetching Items for Library Section: Movies" in "Loading Libraries: Plex"
const shortStepName = (name: string, parentName: string) => {
  let short = name.replace(" for Library Section: ", ": ").replace(/ \[(?:ID|RatingKey): [^\]]*\]$/, "");
  const site = /^([A-Za-z][\w ]{0,19}): /.exec(short);
  if (site && parentName.includes(site[1])) short = short.slice(site[0].length);
  return short;
};

// Phones only show the levels that stand out, the icon already says how the step went
const quietLevel = (level?: string) => level !== "warn" && level !== "error";

const hasDetail = (action: LogAction) =>
  !!action.error ||
  (action.result && Object.keys(action.result).length > 0) ||
  (action.warnings && Object.keys(action.warnings).length > 0);

function LogEntryDetail({ log, title, status }: { log: LogData; title: string; status: EntryStatus }) {
  const steps = flattenSteps(log.actions);

  // Where each step's bar starts and how long it is, from when the first step started
  const starts = steps.map((step) => new Date(step.action.timestamp).getTime()).filter((t) => !isNaN(t));
  const start = starts.length ? Math.min(...starts) : 0;
  const end = Math.max(
    ...steps.map((step) => new Date(step.action.timestamp).getTime() + (step.action.elapsed_us ?? 0) / 1000),
    start + (log.elapsed_us ?? 0) / 1000
  );
  const span = Math.max(end - start, 0.001);

  const json = JSON.stringify(log, null, 2);
  const copyJSON = async () => {
    try {
      await navigator.clipboard.writeText(json);
      toast.success("Copied the log entry");
    } catch {
      toast.error("Couldn't copy the log entry");
    }
  };
  const downloadJSON = () => {
    const url = URL.createObjectURL(new Blob([json], { type: "application/json" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = `log-${title.replace(/\s+/g, "_").toLowerCase()}-${status}.json`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="space-y-3 border-t border-border/60 px-3 py-3">
      {/* The request, on one line */}
      {log.route?.path && (
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs text-muted-foreground">
          {log.route.method && <MethodTag method={log.route.method} />}
          <code className="break-all font-mono text-foreground">{log.route.path}</code>
          {log.route.ip && <span>from {log.route.ip}</span>}
          {log.route.response_bytes !== undefined && <span>{formatBytes(log.route.response_bytes)} sent</span>}
          <span>{formatDateAndTime(log.timestamp)}</span>
          {log.route.params && Object.keys(log.route.params).length > 0 && (
            <div className="flex w-full flex-wrap gap-1.5">
              {Object.entries(log.route.params).map(([key, value]) => (
                <span key={key} className="rounded-md bg-muted px-1.5 py-0.5 font-mono text-[11px]">
                  {key}=
                  <span className="text-foreground">{Array.isArray(value) ? value.join(",") : String(value)}</span>
                </span>
              ))}
            </div>
          )}
        </div>
      )}

      {/* Each step, with a bar for how long it took */}
      {steps.length > 0 && (
        <div className="rounded-lg border border-border/60 bg-background/40 p-1">
          {steps.map((step) => (
            <StepRow
              key={step.path}
              step={step}
              offset={((new Date(step.action.timestamp).getTime() - start) / span) * 100}
              width={((step.action.elapsed_us ?? 0) / 1000 / span) * 100}
            />
          ))}
        </div>
      )}

      <div className="flex flex-wrap gap-2">
        <Button variant="outline" size="sm" onClick={copyJSON}>
          <Copy className="h-3.5 w-3.5" />
          Copy JSON
        </Button>
        <Button variant="outline" size="sm" onClick={downloadJSON}>
          <Download className="h-3.5 w-3.5" />
          Download JSON
        </Button>
      </div>
    </div>
  );
}

function StepRow({ step, offset, width }: { step: Step; offset: number; width: number }) {
  const { action, depth } = step;
  const detail = hasDetail(action);
  // Steps with errors are open to start with
  const [open, setOpen] = useState(!!action.error);
  const status: EntryStatus = action.status === "error" ? "error" : action.status === "warn" ? "warn" : "success";
  const left = Math.min(Math.max(isFinite(offset) ? offset : 0, 0), 99.5);
  const shortName = shortStepName(action.name, step.parentName);
  const chevron = (
    <ChevronRight className={cn("h-3 w-3 shrink-0 text-muted-foreground transition-transform", open && "rotate-90")} />
  );

  return (
    <div style={{ "--depth": depth } as CSSProperties}>
      <button
        type="button"
        disabled={!detail}
        onClick={() => setOpen((prev) => !prev)}
        className={cn(
          "relative grid w-full grid-cols-[minmax(0,1fr)_auto] gap-x-2 rounded-md px-2 py-1.5 text-left sm:grid-cols-[minmax(0,1fr)_minmax(6rem,32%)_auto] sm:items-center sm:gap-3 sm:py-1",
          detail ? "cursor-pointer hover:bg-muted/50" : "cursor-default"
        )}
      >
        {/* On phones, a line for each step it's in instead of a wide indent */}
        {depth > 0 && (
          <span
            aria-hidden
            className="absolute inset-y-0 left-3 w-[calc(var(--depth)*10px)] bg-[repeating-linear-gradient(to_right,var(--border)_0_1px,transparent_1px_10px)] sm:hidden"
          />
        )}
        <span className="flex min-w-0 items-start gap-1.5 pl-[calc(var(--depth)*10px)] sm:items-center sm:pl-[calc(var(--depth)*14px)]">
          {detail ? (
            <span className="hidden sm:block">{chevron}</span>
          ) : (
            <span className="hidden w-3 shrink-0 sm:block" />
          )}
          <StatusIcon status={status} className="mt-px h-3.5 w-3.5 shrink-0 sm:mt-0" />
          {/* Phones show the name and outcome on two lines, wrapped. Bigger screens keep them on one line. */}
          <span className="min-w-0 flex-1 text-xs sm:flex sm:items-center sm:gap-1.5">
            <span className="break-words sm:order-1 sm:min-w-0 sm:truncate" title={action.name}>
              <span className="sm:hidden">{shortName}</span>
              <span className="hidden sm:inline">{action.name}</span>
            </span>
            {action.level && (
              <span
                className={cn(
                  "ml-1.5 shrink-0 text-[10px] font-medium uppercase sm:order-3 sm:ml-0",
                  LEVEL_COLORS[action.level],
                  quietLevel(action.level) && "hidden sm:inline"
                )}
              >
                {action.level}
              </span>
            )}
            {action.outcome && (
              <span className="block break-words text-muted-foreground sm:order-2 sm:min-w-0 sm:truncate">
                {action.outcome}
              </span>
            )}
          </span>
        </span>
        {/* The bar, from when the step started to when it finished */}
        <span className="relative hidden h-1.5 rounded-full bg-muted sm:block">
          <span
            className={cn(
              "absolute inset-y-0 rounded-full",
              status === "error" ? "bg-red-500" : status === "warn" ? "bg-amber-500" : "bg-primary"
            )}
            style={{ left: `${left}%`, width: `max(2px, ${Math.min(Math.max(width, 0), 100 - left)}%)` }}
          />
        </span>
        <span className="flex items-center gap-1 self-start sm:self-center">
          {/* Events happened at a moment, they have no duration */}
          <span className="text-right text-[11px] text-muted-foreground tabular-nums sm:w-14">
            {action.kind === "event"
              ? "event"
              : action.elapsed_us !== undefined
                ? formatElapsed(action.elapsed_us)
                : ""}
          </span>
          {detail && <span className="sm:hidden">{chevron}</span>}
        </span>
      </button>

      {open && detail && (
        <div className="space-y-2 px-2 pt-1 pb-2 pl-[calc(var(--depth)*10px_+_28px)] sm:pl-[calc(var(--depth)*14px_+_26px)]">
          {action.error && (
            <div className="rounded-lg border border-red-500/30 bg-red-500/10 p-2.5 text-xs">
              <p className="font-medium text-red-400">{action.error.message}</p>
              {action.error.help && <p className="mt-1 text-muted-foreground">{action.error.help}</p>}
              {action.error.function && (
                <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                  {action.error.function}
                  {action.error.line_number ? `:${action.error.line_number}` : ""}
                </p>
              )}
              {action.error.detail && Object.keys(action.error.detail).length > 0 && (
                <KeyValues values={action.error.detail} />
              )}
            </div>
          )}
          {action.warnings && Object.keys(action.warnings).length > 0 && (
            <div className="rounded-lg border border-amber-500/30 bg-amber-500/10 p-2.5 text-xs">
              <p className="mb-1 font-medium text-amber-400">Warnings</p>
              <KeyValues values={action.warnings} />
            </div>
          )}
          {action.result && Object.keys(action.result).length > 0 && (
            <div className="rounded-lg border border-border/60 p-2.5 text-xs">
              <p className="mb-1 font-medium text-muted-foreground">Results</p>
              <KeyValues values={action.result} />
            </div>
          )}
        </div>
      )}
    </div>
  );
}

// KeyValues shows an object as names and values, with longer values as JSON
function KeyValues({ values }: { values: Record<string, unknown> }) {
  return (
    // On phones each name is above its value, so long names leave the value room
    <dl className="grid grid-cols-1 gap-x-3 gap-y-1 sm:grid-cols-[minmax(0,auto)_minmax(0,1fr)]">
      {Object.entries(values).map(([key, value]) => (
        <div key={key} className="contents">
          <dt className="font-mono text-[11px] break-all text-muted-foreground sm:truncate">{key}</dt>
          <dd className="min-w-0 text-foreground max-sm:mb-1.5">
            {value === null || value === undefined ? (
              <span className="text-muted-foreground">none</span>
            ) : typeof value === "object" ? (
              <pre className="max-h-48 overflow-auto rounded bg-muted/50 p-1.5 font-mono text-[11px] whitespace-pre-wrap break-words">
                {JSON.stringify(value, null, 2)}
              </pre>
            ) : typeof value === "boolean" ? (
              value ? (
                <Check className="h-3.5 w-3.5 text-emerald-500" aria-label="true" />
              ) : (
                "false"
              )
            ) : (
              <span className="break-words">{String(value)}</span>
            )}
          </dd>
        </div>
      ))}
    </dl>
  );
}
