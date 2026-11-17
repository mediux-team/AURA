"use client";

import { withoutEmptyFieldErrors } from "@/helper/validation/empty-field-errors";
import { ValidateMediuxInfo } from "@/services/validation/mediux";

import React, { useCallback, useEffect, useRef, useState } from "react";

import { GetConnectionColor } from "@/components/settings-onboarding/ConfigSectionMediaServer";
import type { ConfigConnectionStatus } from "@/components/settings-onboarding/ConfigSectionSonarrRadarr";
import { ConnectionStatus, PreferenceCard, PreferenceRow } from "@/components/settings-onboarding/preference-card";
import { MediuxLogoIcon } from "@/components/shared/mediux-logo-icon";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { cn } from "@/lib/cn";

import type { AppConfigMediux } from "@/types/config/config";

interface ConfigSectionMediuxProps {
  value: AppConfigMediux;
  editing: boolean;
  showActions?: boolean; // Show actions hidden while editing, as Settings is always editable
  hideEmptyFieldErrors?: boolean; // Don't turn the card red for empty fields during setup
  onConnectionVerifiedChange?: (verified: boolean, checking: boolean) => void; // Reports whether the connection has been checked and works
  configAlreadyLoaded: boolean;
  dirtyFields?: Partial<Record<keyof AppConfigMediux, boolean>>;
  onChange: <K extends keyof AppConfigMediux>(field: K, value: AppConfigMediux[K]) => void;
  errorsUpdate?: (errors: Partial<Record<keyof AppConfigMediux, string>>) => void;
}

const QUALITY_OPTIONS = ["optimized", "original"] as const;
const SIMULTANEOUS_DOWNLOAD_OPTIONS = [1, 2, 3, 4, 5];
const QUALITY_LABELS: Record<(typeof QUALITY_OPTIONS)[number], string> = {
  optimized: "Optimized",
  original: "Original",
};

export const ConfigSectionMediux: React.FC<ConfigSectionMediuxProps> = ({
  value,
  editing,
  showActions = false,
  hideEmptyFieldErrors = false,
  onConnectionVerifiedChange,
  configAlreadyLoaded,
  dirtyFields = {},
  onChange,
  errorsUpdate,
}) => {
  const runRemoteValidationOnceRef = useRef<boolean>(false);
  const prevErrorsRef = useRef<string>("");

  const [runningRemoteValidation, setRunningRemoteValidation] = useState(false);
  const [remoteTokenError, setRemoteTokenError] = useState<string | null>(null);
  const [testingToken, setTestingToken] = useState(false);
  const [connectionStatus, setConnectionStatus] = useState<ConfigConnectionStatus>({
    status: "unknown",
    color: GetConnectionColor("unknown"),
  });

  // Validation (local + remote)
  const errors = React.useMemo(() => {
    const errs: Partial<Record<keyof AppConfigMediux, string>> = {};
    if (!value.api_token.trim()) errs.api_token = "Token is required.";
    if (!value.download_quality.trim()) errs.download_quality = "Select a download quality.";
    else if (!QUALITY_OPTIONS.includes(value.download_quality as (typeof QUALITY_OPTIONS)[number]))
      errs.download_quality = "Invalid quality option.";
    // Merge remote error (overrides local message for Token if present)
    if (remoteTokenError) errs.api_token = remoteTokenError;
    return errs;
  }, [value.api_token, value.download_quality, remoteTokenError]);

  // Errors that turn the card red
  const displayErrors = React.useMemo(
    () =>
      hideEmptyFieldErrors ? withoutEmptyFieldErrors(errors, value as unknown as Record<string, unknown>) : errors,
    [errors, hideEmptyFieldErrors, value]
  );

  // Emit errors upward
  useEffect(() => {
    if (!errorsUpdate) return;
    const serialized = JSON.stringify(errors);
    if (serialized === prevErrorsRef.current) return;
    prevErrorsRef.current = serialized;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  // Reset remote error and connection status when token text changes
  useEffect(() => {
    setRemoteTokenError(null);
    setConnectionStatus({ status: "unknown", color: GetConnectionColor("unknown") });
  }, [value.api_token]);

  // Report whether the token has been checked and works
  useEffect(() => {
    onConnectionVerifiedChange?.(connectionStatus.status === "ok" && !runningRemoteValidation, runningRemoteValidation);
  }, [connectionStatus.status, runningRemoteValidation, onConnectionVerifiedChange]);

  const runRemoteValidation = useCallback(
    async (showToast = true) => {
      // Nothing to check without a token
      if (!value.api_token.trim()) {
        setConnectionStatus({ status: "unknown", color: GetConnectionColor("unknown") });
        return;
      }
      setRunningRemoteValidation(true);

      setTestingToken(true);
      const start = Date.now();
      const { valid, message } = await ValidateMediuxInfo(value, showToast);
      const elapsed = Date.now() - start;
      const minDelay = 400; // milliseconds

      if (elapsed < minDelay) {
        await new Promise((resolve) => setTimeout(resolve, minDelay - elapsed));
      }

      setTestingToken(false);

      if (valid) {
        setRemoteTokenError(null);
        setConnectionStatus({ status: "ok", color: GetConnectionColor("ok") });
      } else {
        setRemoteTokenError(message || "Token invalid");
        setConnectionStatus({ status: "error", color: GetConnectionColor("error") });
      }
      setRunningRemoteValidation(false);
    },
    [value, setRemoteTokenError, setTestingToken]
  );

  // If the config is already loaded, we can run validation
  useEffect(() => {
    if (runRemoteValidationOnceRef.current) return;
    if (configAlreadyLoaded) {
      runRemoteValidation(false);
      runRemoteValidationOnceRef.current = true;
    }
  }, [configAlreadyLoaded, runRemoteValidation]);

  return (
    <PreferenceCard
      icon={MediuxLogoIcon}
      title="MediUX"
      status={<ConnectionStatus status={connectionStatus.status} checking={runningRemoteValidation} />}
      invalid={Object.values(displayErrors).some(Boolean)}
      action={
        !(editing && !showActions) && (
          <Button
            variant="outline"
            size="sm"
            disabled={testingToken}
            onClick={() => runRemoteValidation()}
            className="cursor-pointer"
          >
            {testingToken ? "Testing..." : "Test Token"}
          </Button>
        )
      }
    >
      <PreferenceRow
        label="Token"
        help="The personal API token from your MediUX account."
        htmlFor="mediux-token"
        dirty={dirtyFields.api_token}
        error={errors.api_token}
        stacked
      >
        <Input
          id="mediux-token"
          disabled={!editing}
          placeholder="MediUX API token"
          value={value.api_token}
          onChange={(e) => onChange("api_token", e.target.value)}
          onBlur={() => {
            runRemoteValidation();
          }}
          className={cn(dirtyFields.api_token && "border-amber-500")}
        />
      </PreferenceRow>

      <PreferenceRow
        label="Download Quality"
        help="Optimized images are smaller. Original images are the full quality, and the largest."
        htmlFor="mediux-download-quality-trigger"
        dirty={dirtyFields.download_quality}
        error={errors.download_quality}
        stackOnPhones
      >
        <Select
          disabled={!editing}
          value={value.download_quality}
          onValueChange={(v) => onChange("download_quality", v as AppConfigMediux["download_quality"])}
        >
          <SelectTrigger
            id="mediux-download-quality-trigger"
            className={cn("w-full cursor-pointer sm:w-44", dirtyFields.download_quality && "border-amber-500")}
          >
            <SelectValue placeholder="Select quality..." />
          </SelectTrigger>
          <SelectContent>
            {QUALITY_OPTIONS.map((q) => (
              <SelectItem key={q} value={q} className="cursor-pointer">
                {QUALITY_LABELS[q]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </PreferenceRow>

      <PreferenceRow
        label="Simultaneous Downloads"
        description="Images downloaded at once."
        help="How many images each download gets at once. The Download Queue also downloads this many sets at once. More is faster, but puts more load on MediUX."
        htmlFor="mediux-simultaneous-downloads-trigger"
        dirty={dirtyFields.simultaneous_downloads}
        stackOnPhones
      >
        <Select
          disabled={!editing}
          value={String(value.simultaneous_downloads || 3)}
          onValueChange={(v) => onChange("simultaneous_downloads", Number(v))}
        >
          <SelectTrigger
            id="mediux-simultaneous-downloads-trigger"
            className={cn("w-full cursor-pointer sm:w-44", dirtyFields.simultaneous_downloads && "border-amber-500")}
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {/* A value set in the config file is shown too */}
            {[...new Set([...SIMULTANEOUS_DOWNLOAD_OPTIONS, value.simultaneous_downloads || 3])].map((n) => (
              <SelectItem key={n} value={String(n)} className="cursor-pointer">
                {n}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </PreferenceRow>
    </PreferenceCard>
  );
};
