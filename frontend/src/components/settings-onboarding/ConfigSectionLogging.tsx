"use client";

import { ClearLogFiles } from "@/services/logs/clear";
import { ScrollText } from "lucide-react";
import { toast } from "sonner";

import React, { useEffect, useRef } from "react";

import { useRouter } from "next/navigation";

import { PreferenceCard, PreferenceRow } from "@/components/settings-onboarding/preference-card";
import { ConfirmDestructiveDialogActionButton } from "@/components/shared/dialog-destructive-action";
import { NumberInput } from "@/components/shared/number-input";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { cn } from "@/lib/cn";

import type { AppConfigLogging } from "@/types/config/config";

interface ConfigSectionLoggingProps {
  value: AppConfigLogging;
  editing: boolean;
  showActions?: boolean; // Show actions hidden while editing, as Settings is always editable
  dirtyFields?: Partial<Record<keyof AppConfigLogging, boolean>>;
  onChange: <K extends keyof AppConfigLogging>(field: K, value: AppConfigLogging[K]) => void;
  errorsUpdate?: (errors: Partial<Record<keyof AppConfigLogging, string>>) => void;
}

const LOG_LEVEL_OPTIONS = ["TRACE", "DEBUG", "INFO", "WARN", "ERROR"] as const;
const LOG_LEVEL_DESCRIPTIONS: Record<(typeof LOG_LEVEL_OPTIONS)[number], string> = {
  TRACE: "Logs everything, step by step. Only for tracking down a problem.",
  DEBUG: "Logs details for troubleshooting.",
  INFO: "Logs what aura does, like downloads and jobs.",
  WARN: "Only logs problems, and things that didn't go as expected.",
  ERROR: "Only logs failures.",
};

export const ConfigSectionLogging: React.FC<ConfigSectionLoggingProps> = ({
  value,
  editing,
  showActions = false,
  dirtyFields = {},
  onChange,
  errorsUpdate,
}) => {
  const router = useRouter();
  const prevErrorsRef = useRef<string>("");

  const errors = React.useMemo(() => {
    const errs: Partial<Record<keyof AppConfigLogging, string>> = {};
    if (!value.level?.trim()) errs.level = "Level is required.";
    else if (!LOG_LEVEL_OPTIONS.includes(value.level as (typeof LOG_LEVEL_OPTIONS)[number]))
      errs.level = "Invalid log level.";
    return errs;
  }, [value.level]);

  useEffect(() => {
    if (!errorsUpdate) return;
    const ser = JSON.stringify(errors);
    if (ser === prevErrorsRef.current) return;
    prevErrorsRef.current = ser;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  const handleViewLogs = () => {
    router.push("/logs");
  };

  const handleClearOldLogs = async () => {
    try {
      const response = await ClearLogFiles();
      if (response.status === "error") {
        toast.error(response.error?.message || "Failed to clear old logs");
        return;
      }
      toast.success(response.data?.message || "Old logs cleared successfully");
    } catch {
      toast.error("An unexpected error occurred");
    }
  };

  // If no level is set, default to INFO
  useEffect(() => {
    if (!value.level) {
      onChange("level", "INFO");
    }
  }, [value.level, onChange]);

  return (
    <PreferenceCard
      icon={ScrollText}
      title="Logging"
      invalid={Object.values(errors).some(Boolean)}
      action={
        !(editing && !showActions) && (
          <Button variant="outline" size="sm" onClick={handleViewLogs} className="cursor-pointer">
            View Logs
          </Button>
        )
      }
    >
      <PreferenceRow
        label="Level"
        help={
          <ul className="space-y-1">
            {LOG_LEVEL_OPTIONS.map((level) => (
              <li key={level}>
                <span className="font-mono font-medium">{level}</span> {LOG_LEVEL_DESCRIPTIONS[level]}
              </li>
            ))}
          </ul>
        }
        htmlFor="logging-level-trigger"
        dirty={dirtyFields.level}
        error={errors.level}
        stackOnPhones
      >
        <Select
          disabled={!editing}
          value={value.level}
          onValueChange={(v) => onChange("level", v as AppConfigLogging["level"])}
        >
          <SelectTrigger
            id="logging-level-trigger"
            className={cn("w-full cursor-pointer sm:w-44", dirtyFields.level && "border-amber-500")}
          >
            <SelectValue placeholder="Select level..." />
          </SelectTrigger>
          <SelectContent>
            {LOG_LEVEL_OPTIONS.map((lvl) => (
              <SelectItem key={lvl} value={lvl} className="cursor-pointer">
                {lvl}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </PreferenceRow>

      <PreferenceRow
        label="Keep Old Logs (days)"
        help="Only this many days of logs are kept, the oldest are deleted first. Old files are deleted when either limit is reached."
        htmlFor="logging-keep-days"
        dirty={dirtyFields.keep_days}
      >
        <div className="w-24">
          <NumberInput
            id="logging-keep-days"
            disabled={!editing}
            value={value.keep_days}
            onChange={(days) => onChange("keep_days", days)}
            placeholder="7"
            min={1}
            max={365}
          />
        </div>
      </PreferenceRow>

      <PreferenceRow
        label="Keep Old Logs (files)"
        help="Only this many old log files are kept, the oldest are deleted first. Old files are deleted when either limit is reached."
        htmlFor="logging-keep-files"
        dirty={dirtyFields.keep_files}
      >
        <div className="w-24">
          <NumberInput
            id="logging-keep-files"
            disabled={!editing}
            value={value.keep_files}
            onChange={(files) => onChange("keep_files", files)}
            placeholder="7"
            min={1}
            max={100}
          />
        </div>
      </PreferenceRow>

      <PreferenceRow label="Log File" stacked>
        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
          <Input disabled value={value.file || ""} placeholder="aura.log" className="font-mono text-xs sm:text-sm" />
          {!(editing && !showActions) && (
            <ConfirmDestructiveDialogActionButton
              onConfirm={handleClearOldLogs}
              title="Clear Old Logs?"
              description="This will permanently delete all old log files. Are you sure you want to continue?"
              confirmText="Yes, Clear Logs"
              cancelText="Cancel"
              variant="outline"
              className="shrink-0 cursor-pointer text-destructive hover:text-red-500"
            >
              Clear Old Logs
            </ConfirmDestructiveDialogActionButton>
          )}
        </div>
      </PreferenceRow>
    </PreferenceCard>
  );
};
