"use client";

import { formatDateAndTime } from "@/helper/format-date-last-updates";
import { ReturnErrorMessage } from "@/services/api-error-return";
import { GetAppConfigStatus } from "@/services/config/status";
import type { AppConfigSection } from "@/services/config/update-section";
import type { JobInfo, JobSchedule } from "@/services/jobs/get";
import { GetAllJobs } from "@/services/jobs/get";
import { RunJob } from "@/services/jobs/run";
import cronstrue from "cronstrue";
import { CalendarClock, History, Loader2, Play, RefreshCcw, ScrollText } from "lucide-react";
import { toast } from "sonner";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import Link from "next/link";
import { useRouter } from "next/navigation";

import { ConfigSaveStatus } from "@/components/settings-onboarding/ConfigSaveStatus";
import { ErrorMessage } from "@/components/shared/error-message";
import Loader from "@/components/shared/loader";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";

import { cn } from "@/lib/cn";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";

import { useConfigAutosave } from "@/hooks/use-config-autosave";

import type { APIResponse } from "@/types/api/api-response";
import type { AppConfig, AppConfigJobSetting, AppConfigJobs } from "@/types/config/config";
import { defaultAppConfig } from "@/types/config/config-default-app";

const AUTOSAVE_SECTIONS: readonly AppConfigSection[] = ["jobs"];

// How often the jobs are got again, while one is running and otherwise
const RUNNING_POLL_MS = 2500;
const IDLE_POLL_MS = 30_000;

const validateCron = (expr: string): string | null => {
  const trimmed = expr.trim();
  if (!trimmed) return "A schedule is needed while the job is on.";
  try {
    cronstrue.toString(trimmed);
    return null;
  } catch {
    return "Not a valid cron expression.";
  }
};

// describeCron returns the schedule in words, e.g. "At 04:00 AM"
const describeCron = (expr: string): string | null => {
  try {
    return cronstrue.toString(expr.trim());
  } catch {
    return null;
  }
};

// The usual schedules, Custom is any other cron expression
const SCHEDULE_PRESETS = [
  { label: "Every 5 minutes", cron: "*/5 * * * *" },
  { label: "Every 10 minutes", cron: "*/10 * * * *" },
  { label: "Every 30 minutes", cron: "*/30 * * * *" },
  { label: "Every hour", cron: "0 * * * *" },
  { label: "Every 6 hours", cron: "0 */6 * * *" },
  { label: "Every 12 hours", cron: "0 */12 * * *" },
  { label: "Every day at 3 AM", cron: "0 3 * * *" },
  { label: "Every Sunday at 3 AM", cron: "0 3 * * 0" },
];
const CUSTOM = "custom";

// A cron expression written the same way, so "0 */1 * * *" matches "0 * * * *"
const normalizeCron = (expr: string) =>
  expr
    .trim()
    .split(/\s+/)
    .map((field) => (field === "*/1" ? "*" : field))
    .join(" ");
const presetFor = (expr: string, presets: JobSchedule[] = SCHEDULE_PRESETS) =>
  presets.find((preset) => preset.cron === normalizeCron(expr));

// withJobValues fills in the schedules a job uses when its settings are left at the default
const withJobValues = (cfg: AppConfig, jobs: JobInfo[]): AppConfig => {
  const filled = { ...cfg.jobs } as Record<string, AppConfigJobSetting>;
  for (const job of jobs) {
    const setting = filled[job.id] ?? { cron: "" };
    filled[job.id] = { enabled: setting.enabled ?? job.enabled, cron: setting.cron || job.spec };
  }
  return { ...cfg, jobs: filled as unknown as AppConfigJobs };
};

// The backend sends run times with their time zone
const parseServerTimestamp = (value: string): number => {
  if (!value) return NaN;
  return new Date(value).getTime();
};

// Renders a millisecond duration as an at-a-glance label: "45s", "5 min", "6 hours", "2 days"
const formatDuration = (ms: number): string => {
  const seconds = Math.floor(ms / 1000);
  if (seconds < 60) return `${seconds}s`;

  const minutes = Math.floor(ms / (60 * 1000));
  if (minutes < 60) return `${minutes} min`;

  const hours = Math.floor(ms / (60 * 60 * 1000));
  if (hours < 24) return `${hours} ${hours === 1 ? "hour" : "hours"}`;

  const days = Math.floor(ms / (24 * 60 * 60 * 1000));
  return `${days} ${days === 1 ? "day" : "days"}`;
};

const formatNextRun = (targetMs: number, nowMs: number): string => {
  const diffMs = targetMs - nowMs;
  if (diffMs <= 0) return "due now";
  return `in ${formatDuration(diffMs)}`;
};

const formatPrevRun = (targetMs: number, nowMs: number): string => {
  const diffMs = nowMs - targetMs;
  if (diffMs < 60 * 1000) return "just now";
  return `${formatDuration(diffMs)} ago`;
};

// How long a run took, like "under a second", "12s" or "3 min"
const formatRunTime = (ms: number) => (ms < 1000 ? "under a second" : formatDuration(ms));

// How the jobs are sorted, remembered in this browser
type JobSort = "name" | "next";
const JOB_SORT_KEY = "aura-jobs-sort";

// The jobs by next run, soonest first. Jobs without a next run, like ones that are off, go last.
const orderByNextRun = (items: JobInfo[]) =>
  [...items]
    .sort((a, b) => {
      const nextA = parseServerTimestamp(a.next_run);
      const nextB = parseServerTimestamp(b.next_run);
      return (
        (Number.isNaN(nextA) ? Infinity : nextA) - (Number.isNaN(nextB) ? Infinity : nextB) ||
        a.job_name.localeCompare(b.job_name)
      );
    })
    .map((job) => job.id);

const toggleIn = (set: Set<string>, id: string) => {
  const next = new Set(set);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
};

export default function JobsPage() {
  const router = useRouter();
  const setSearchQuery = useSearchQueryStore((state) => state.setSearchQuery);

  // States - Loading & Error
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<APIResponse<JobInfo[]> | null>(null);

  // Jobs asked to run, until the list says they're running
  const [startingIds, setStartingIds] = useState<Set<string>>(new Set());
  // Cards showing their whole description, and cards with the custom schedule open
  const [expandedIds, setExpandedIds] = useState<Set<string>>(new Set());
  const [customIds, setCustomIds] = useState<Set<string>>(new Set());

  // The sort, and the next run order from when it was last worked out, so cards don't move while the times change
  const [sortBy, setSortBy] = useState<JobSort>("name");
  const [nextRunOrder, setNextRunOrder] = useState<string[]>([]);
  useEffect(() => {
    try {
      if (localStorage.getItem(JOB_SORT_KEY) === "next") setSortBy("next");
    } catch {
      // Without localStorage, the jobs are sorted by name
    }
  }, []);
  const changeSort = (sort: JobSort) => {
    setSortBy(sort);
    if (sort === "next") setNextRunOrder(orderByNextRun(jobs));
    try {
      localStorage.setItem(JOB_SORT_KEY, sort);
    } catch {
      // It's only remembered when localStorage works
    }
  };

  // States - Data
  const [jobs, setJobs] = useState<JobInfo[]>([]);
  const [savedConfig, setSavedConfig] = useState<AppConfig>(() => defaultAppConfig());
  const [draftConfig, setDraftConfig] = useState<AppConfig>(() => defaultAppConfig());

  // Ticks once a second so the run times stay live without getting the jobs again
  const [now, setNow] = useState<number>(() => Date.now());
  useEffect(() => {
    const interval = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(interval);
  }, []);

  // The saved jobs the run times were last loaded for
  const lastSavedJobs = useRef("");

  // Get the jobs again. They stay in the order aura lists them, so a card doesn't move while it's being edited.
  const fetchJobs = useCallback(async (): Promise<JobInfo[] | null> => {
    const response = await GetAllJobs();
    if (response.status === "error") {
      setError(ReturnErrorMessage<JobInfo[]>(response.error?.message || "Failed to fetch jobs"));
      return null;
    }
    const items = response.data?.jobs || [];
    setJobs(items);
    setError(null);
    // A job that's running now isn't starting any more
    setStartingIds((previous) => {
      if (previous.size === 0) return previous;
      const next = new Set([...previous].filter((id) => !items.find((job) => job.id === id)?.running));
      return next.size === previous.size ? previous : next;
    });
    return items;
  }, []);

  const loadPage = useCallback(async () => {
    setLoading(true);
    const configResponse = await GetAppConfigStatus();
    if (configResponse.status === "error") {
      setError(ReturnErrorMessage<JobInfo[]>(configResponse.error?.message || "Failed to fetch configuration"));
      setLoading(false);
      return;
    }
    const items = await fetchJobs();
    setNextRunOrder(orderByNextRun(items ?? []));
    const cfg = withJobValues(configResponse.data?.status.current_setup ?? defaultAppConfig(), items ?? []);
    lastSavedJobs.current = JSON.stringify(cfg.jobs);
    setSavedConfig(cfg);
    setDraftConfig(cfg);
    setLoading(false);
  }, [fetchJobs]);

  useEffect(() => {
    void loadPage();
  }, [loadPage]);

  // Get the jobs often while one is running, so it shows when it finishes, and now and then otherwise
  const anyRunning = startingIds.size > 0 || jobs.some((job) => job.running);
  useEffect(() => {
    if (loading) return;
    const timer = setInterval(() => void fetchJobs(), anyRunning ? RUNNING_POLL_MS : IDLE_POLL_MS);
    return () => clearInterval(timer);
  }, [anyRunning, loading, fetchJobs]);

  // A job that isn't on has no schedule to check
  const validationErrors = useMemo(() => {
    const errors: Record<string, string> = {};
    for (const [id, setting] of Object.entries(draftConfig.jobs ?? {}) as [string, AppConfigJobSetting][]) {
      const schedules = jobs.find((job) => job.id === id)?.schedules;
      const cronErr = !setting.enabled
        ? null
        : schedules?.length
          ? presetFor(setting.cron, schedules)
            ? null
            : "Choose one of the schedules."
          : validateCron(setting.cron);
      if (cronErr) errors[id] = cronErr;
    }
    return { jobs: errors };
  }, [draftConfig.jobs, jobs]);

  // Saved messages name the job, e.g. "AutoDownload turned off"
  const jobSettingLabel = useCallback(
    (section: AppConfigSection, path: string) => {
      if (section !== "jobs") return undefined;
      const [id, field] = path.split(".");
      const name = jobs.find((job) => job.id === id)?.job_name;
      if (!name) return undefined;
      return field === "cron" ? `${name} schedule` : name;
    },
    [jobs]
  );

  // The saved jobs section leaves out settings at their default, so fill them in again
  const jobsRef = useRef<JobInfo[]>([]);
  jobsRef.current = jobs;
  const fillJobValues = useCallback(
    (set: React.Dispatch<React.SetStateAction<AppConfig>>): React.Dispatch<React.SetStateAction<AppConfig>> =>
      (update) =>
        set((prev) => withJobValues(typeof update === "function" ? update(prev) : update, jobsRef.current)),
    []
  );
  const setSavedJobsConfig = useMemo(() => fillJobValues(setSavedConfig), [fillJobValues]);
  const setDraftJobsConfig = useMemo(() => fillJobValues(setDraftConfig), [fillJobValues]);

  const { saveState, isBlockedByErrors, retry } = useConfigAutosave({
    sections: AUTOSAVE_SECTIONS,
    savedConfig,
    draftConfig,
    setSavedConfig: setSavedJobsConfig,
    setDraftConfig: setDraftJobsConfig,
    validationErrors,
    settingLabel: jobSettingLabel,
  });

  // Get the next run times again once a schedule is saved
  const savedJobs = JSON.stringify(savedConfig.jobs ?? {});
  useEffect(() => {
    if (loading || lastSavedJobs.current === savedJobs) return;
    lastSavedJobs.current = savedJobs;
    void fetchJobs();
  }, [savedJobs, loading, fetchJobs]);

  const updateJob = <K extends keyof AppConfigJobSetting>(jobId: string, field: K, value: AppConfigJobSetting[K]) => {
    setDraftConfig((prev) => ({
      ...prev,
      jobs: {
        ...prev.jobs,
        [jobId]: { ...prev.jobs[jobId as keyof AppConfigJobs], [field]: value },
      },
    }));
  };

  const handleRunJobNowClick = async (job: JobInfo) => {
    setStartingIds((previous) => new Set(previous).add(job.id));
    const response = await RunJob(job.id);
    if (response.status === "error") {
      setStartingIds((previous) => {
        const next = new Set(previous);
        next.delete(job.id);
        return next;
      });
      toast.error(response.error?.message || `Failed to run "${job.job_name}"`);
      return;
    }
    void fetchJobs();
  };

  const handleRefreshClick = async () => {
    setLoading(true);
    const items = await fetchJobs();
    if (items) setNextRunOrder(orderByNextRun(items));
    setLoading(false);
  };

  // The jobs in the chosen order. A job not in the next run order yet goes last.
  const sortedJobs = useMemo(() => {
    if (sortBy === "name") return [...jobs].sort((a, b) => a.job_name.localeCompare(b.job_name));
    const position = (id: string) => (nextRunOrder.includes(id) ? nextRunOrder.indexOf(id) : Infinity);
    return [...jobs].sort((a, b) => position(a.id) - position(b.id));
  }, [jobs, sortBy, nextRunOrder]);

  // Opens the Logs page searching for the job's runs
  const openLogs = (job: JobInfo) => {
    setSearchQuery(job.log_name || job.job_name);
    router.push("/logs");
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-4 sm:px-6">
      {/* Header */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="min-w-0">
          <h1 className="text-2xl font-semibold">Jobs</h1>
          <p className="text-sm text-muted-foreground">
            Background jobs that keep aura up to date. Changes save automatically. Jobs start a few minutes after their
            time, a different few for each aura, so they don&apos;t all ask MediUX at once. Backup Database starts on
            time.
          </p>
        </div>
        <div className="flex shrink-0 flex-wrap items-center gap-3">
          {/* Sort by name or by next run */}
          <div
            role="radiogroup"
            aria-label="Sort jobs"
            className="flex rounded-lg bg-muted/40 p-1 ring-1 ring-inset ring-border/60"
          >
            {(
              [
                { value: "name", label: "A–Z" },
                { value: "next", label: "Next run" },
              ] as const
            ).map((option) => (
              <button
                key={option.value}
                type="button"
                role="radio"
                aria-checked={sortBy === option.value}
                onClick={() => changeSort(option.value)}
                className={cn(
                  "h-7 cursor-pointer rounded-md px-2.5 text-xs font-medium whitespace-nowrap transition-colors",
                  sortBy === option.value
                    ? "bg-primary/15 text-primary ring-1 ring-inset ring-primary/40"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {option.label}
              </button>
            ))}
          </div>
          <ConfigSaveStatus
            state={saveState.jobs}
            blockedByErrors={isBlockedByErrors("jobs")}
            onRetry={() => void retry("jobs")}
          />
          <Button
            variant="outline"
            size="sm"
            onClick={handleRefreshClick}
            disabled={loading}
            className="cursor-pointer"
          >
            <RefreshCcw className={cn("h-4 w-4", loading && "animate-spin")} />
            Refresh
          </Button>
        </div>
      </div>

      {loading && jobs.length === 0 ? (
        <Loader />
      ) : error ? (
        <ErrorMessage error={error} />
      ) : jobs.length === 0 ? (
        <ErrorMessage error={ReturnErrorMessage<string>("No jobs found")} />
      ) : (
        <div className="grid gap-3 md:grid-cols-2">
          {sortedJobs.map((job) => {
            const draft = draftConfig.jobs?.[job.id as keyof AppConfigJobs] ?? {
              enabled: job.enabled,
              cron: job.spec,
            };
            const saved = savedConfig.jobs?.[job.id as keyof AppConfigJobs];
            const enabled = draft.enabled ?? false;
            const changed = !!saved && (enabled !== (saved.enabled ?? false) || draft.cron !== saved.cron);
            const cronErr = validationErrors.jobs[job.id] ?? null;
            const schedule = !cronErr && enabled ? describeCron(draft.cron) : null;
            // A job with its own schedules can only use those
            const fixedSchedules = !!job.schedules?.length;
            const presets = fixedSchedules ? job.schedules! : SCHEDULE_PRESETS;
            const preset = presetFor(draft.cron, presets);
            const showCustom = !fixedSchedules && (customIds.has(job.id) || !preset);

            const running = !!job.running || startingIds.has(job.id);
            const last = job.last_run;
            const lastTook = last
              ? parseServerTimestamp(last.finished_at) - parseServerTimestamp(last.started_at)
              : NaN;
            const runningFor = job.running_since ? now - parseServerTimestamp(job.running_since) : NaN;
            const status: "running" | "failed" | "problems" | "ok" | "none" = running
              ? "running"
              : !last
                ? "none"
                : last.error
                  ? "failed"
                  : last.problems
                    ? "problems"
                    : "ok";

            const nextRunLabel = job.enabled
              ? job.next_run
                ? formatNextRun(parseServerTimestamp(job.next_run), now)
                : "—"
              : "Off";
            const prevRun = last?.finished_at || job.prev_run;
            const prevRunLabel = prevRun ? formatPrevRun(parseServerTimestamp(prevRun), now) : null;
            const expanded = expandedIds.has(job.id);

            return (
              <div
                key={job.id}
                className={cn(
                  "flex flex-col gap-3 rounded-xl border bg-card/40 p-4 transition-colors",
                  changed ? "border-amber-500/60" : "border-border/60"
                )}
              >
                {/* Name, status and on/off */}
                <div className="flex items-start justify-between gap-3">
                  <div className={cn("min-w-0 flex-1", !enabled && "opacity-60")}>
                    <div className="flex items-center gap-2">
                      <StatusDot status={status} />
                      <h3 className="min-w-0 font-semibold leading-tight break-words">
                        {job.job_name || "Unknown job"}
                      </h3>
                      {!enabled && (
                        <span className="rounded-full bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">
                          Off
                        </span>
                      )}
                    </div>
                    {job.description && (
                      <div className="mt-1 flex items-start gap-1 text-sm text-muted-foreground">
                        <p className={cn("min-w-0 flex-1", !expanded && "line-clamp-1")}>{job.description}</p>
                        <button
                          type="button"
                          onClick={() => setExpandedIds((previous) => toggleIn(previous, job.id))}
                          className="shrink-0 cursor-pointer text-xs font-medium text-primary hover:underline"
                        >
                          {expanded ? "less" : "more"}
                        </button>
                      </div>
                    )}
                  </div>
                  <Switch
                    checked={enabled}
                    onCheckedChange={(v) => updateJob(job.id, "enabled", v)}
                    aria-label={`Turn ${job.job_name} on or off`}
                    className="mt-0.5 cursor-pointer"
                  />
                </div>

                {/* Schedule, from the usual ones or written as cron */}
                <div className={cn("space-y-1.5", !enabled && "opacity-60")}>
                  <div className="flex flex-wrap items-center gap-2">
                    <Select
                      disabled={!enabled}
                      value={showCustom ? CUSTOM : (preset?.cron ?? "")}
                      onValueChange={(value) => {
                        if (value === CUSTOM) {
                          setCustomIds((previous) => new Set(previous).add(job.id));
                          return;
                        }
                        setCustomIds((previous) => {
                          const next = new Set(previous);
                          next.delete(job.id);
                          return next;
                        });
                        updateJob(job.id, "cron", value);
                      }}
                    >
                      <SelectTrigger
                        aria-label={`${job.job_name} schedule`}
                        className="h-9 min-w-44 flex-1 cursor-pointer sm:flex-none"
                      >
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {presets.map((option) => (
                          <SelectItem key={option.cron} value={option.cron} className="cursor-pointer">
                            {option.label}
                          </SelectItem>
                        ))}
                        {!fixedSchedules && (
                          <SelectItem value={CUSTOM} className="cursor-pointer">
                            Custom
                          </SelectItem>
                        )}
                      </SelectContent>
                    </Select>
                    {showCustom && (
                      <Input
                        id={`job-cron-${job.id}`}
                        disabled={!enabled}
                        placeholder="0 3 * * *"
                        value={draft.cron}
                        aria-label={`${job.job_name} cron expression`}
                        onChange={(e) => updateJob(job.id, "cron", e.target.value)}
                        className={cn(
                          "h-9 min-w-36 flex-1 font-mono text-sm",
                          cronErr ? "border-red-500" : changed && "border-amber-500"
                        )}
                      />
                    )}
                  </div>
                  {cronErr ? (
                    <p className="text-xs text-red-500">{cronErr}</p>
                  ) : showCustom && schedule ? (
                    <p className="text-xs text-muted-foreground">
                      {schedule}.{" "}
                      <Link
                        className="text-primary hover:underline"
                        href="https://crontab.guru/"
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        Help with cron
                      </Link>
                    </p>
                  ) : null}
                </div>

                {/* The last run, the next one, and Run Now */}
                <div className="mt-auto flex flex-wrap items-center gap-x-4 gap-y-2 border-t border-border/60 pt-3">
                  <div className="flex min-w-48 flex-1 flex-col gap-1 text-xs text-muted-foreground">
                    {running ? (
                      <span className="flex items-center gap-1.5 font-medium text-primary">
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                        Running
                        {Number.isFinite(runningFor) && runningFor >= 1000 && ` for ${formatDuration(runningFor)}`}…
                      </span>
                    ) : (
                      prevRunLabel && (
                        <span
                          className="flex min-w-0 items-start gap-1.5"
                          title={formatDateAndTime(prevRun) || undefined}
                        >
                          <History className="mt-px h-3.5 w-3.5 shrink-0" />
                          <span className="min-w-0">
                            Last {prevRunLabel}
                            {Number.isFinite(lastTook) && `, took ${formatRunTime(lastTook)}`}
                            {status === "failed" && <span className="text-red-400"> · Failed: {last?.error}</span>}
                            {status === "problems" && (
                              <span className="text-amber-400">
                                {" "}
                                · {last?.problems} {last?.problems === 1 ? "step" : "steps"} had an error
                              </span>
                            )}
                          </span>
                        </span>
                      )
                    )}
                    <span className="flex items-center gap-1.5" title={formatDateAndTime(job.next_run) || undefined}>
                      <CalendarClock className="h-3.5 w-3.5 shrink-0" />
                      Next {nextRunLabel}
                    </span>
                  </div>

                  <div className="ml-auto flex items-center gap-1.5">
                    {prevRunLabel && (
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => openLogs(job)}
                        className="cursor-pointer text-muted-foreground hover:text-foreground"
                        title="This job's runs in Logs"
                      >
                        <ScrollText className="h-4 w-4" />
                        Logs
                      </Button>
                    )}
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => handleRunJobNowClick(job)}
                      disabled={running}
                      className="cursor-pointer"
                    >
                      {running ? <Loader2 className="h-4 w-4 animate-spin" /> : <Play className="h-4 w-4" />}
                      {running ? "Running" : "Run Now"}
                    </Button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

// A dot for how the last run went, spinning while it runs
function StatusDot({ status }: { status: "running" | "failed" | "problems" | "ok" | "none" }) {
  if (status === "running")
    return <Loader2 className="h-3 w-3 shrink-0 animate-spin text-primary" aria-label="Running" />;
  const label = {
    failed: "Last run failed",
    problems: "Last run had errors",
    ok: "Last run went fine",
    none: "Not run yet",
  }[status];
  return (
    <span
      title={label}
      aria-label={label}
      className={cn(
        "h-2 w-2 shrink-0 rounded-full",
        status === "failed" && "bg-red-500",
        status === "problems" && "bg-amber-400",
        status === "ok" && "bg-emerald-400",
        status === "none" && "bg-muted-foreground/40"
      )}
    />
  );
}
