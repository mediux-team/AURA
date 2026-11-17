import { ValidateURL } from "@/helper/validation/validate-url";
import { ValidateSonarrRadarrInfo } from "@/services/validation/sonarr-radarr";
import { Clapperboard, Film, Plus, Trash2, Tv } from "lucide-react";

import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { GetConnectionColor } from "@/components/settings-onboarding/ConfigSectionMediaServer";
import {
  ConnectionStatus,
  PreferenceAddBar,
  PreferenceCard,
  PreferenceRow,
} from "@/components/settings-onboarding/preference-card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { cn } from "@/lib/cn";

import type {
  AppConfigMediaServerLibrary,
  AppConfigSonarrRadarrApp,
  AppConfigSonarrRadarrApps,
} from "@/types/config/config";

interface ConfigSectionSonarrRadarrProps {
  value: AppConfigSonarrRadarrApps;
  editing: boolean;
  dirtyFields?: {
    applications?: Array<Partial<{ type: boolean; library: boolean; url: boolean; api_token: boolean }>>;
  };
  onChange: <K extends keyof AppConfigSonarrRadarrApps>(field: K, value: AppConfigSonarrRadarrApps[K]) => void;
  errorsUpdate?: (errors: Record<string, string>) => void;
  configAlreadyLoaded: boolean;
  onConnectionVerifiedChange?: (verified: boolean, checking: boolean) => void; // Reports whether the connection has been checked and works
  libraries: AppConfigMediaServerLibrary[];
}

const SR_TYPES = ["Sonarr", "Radarr"] as const;

export type ConfigConnectionStatus = {
  status: "ok" | "error" | "unknown";
  color: "green-500" | "red-500" | "gray-500";
};

export const CONNECTION_STATUS_COLORS_BG: Record<string, string> = {
  ok: "bg-green-500",
  error: "bg-red-500",
  unknown: "bg-gray-400",
};

export const ConfigSectionSonarrRadarr: React.FC<ConfigSectionSonarrRadarrProps> = ({
  value,
  editing,
  dirtyFields = {},
  onChange,
  errorsUpdate,
  configAlreadyLoaded,
  onConnectionVerifiedChange,
  libraries,
}) => {
  const prevErrorsRef = useRef<string>("");
  const hasRunInitialValidation = useRef(false);

  // Local select state for adding new application
  const [newAppType, setNewAppType] = useState<string>("Sonarr");

  const apps = useMemo(() => (Array.isArray(value.applications) ? value.applications : []), [value.applications]);

  // State to track app connection testing
  const [appConnectionStatus, setAppConnectionStatus] = useState<Record<number, ConfigConnectionStatus>>({});
  // Connections that have been checked and work, by URL and API key
  const [verifiedConnections, setVerifiedConnections] = useState<Set<string>>(() => new Set());
  const [checkingConnections, setCheckingConnections] = useState(0);
  const [testingApps, setTestingApps] = useState<Record<number, boolean>>({});
  const [remoteTokenErrors, setRemoteTokenErrors] = useState<Record<number, string | null>>({});

  // ----- Validation -----
  const errors = useMemo(() => {
    const errs: Record<string, string> = {};

    apps.forEach((app, index) => {
      if (!app.type) {
        errs[`Applications.[${index}].Type`] = "Type is required";
      } else {
        if (!SR_TYPES.includes(app.type as (typeof SR_TYPES)[number])) {
          errs[`Applications.[${index}].Type`] = "Invalid Type, must be Sonarr or Radarr";
        }
      }
      if (!app.library) {
        errs[`Applications.[${index}].Library`] = "Library is required";
      }
      if (!app.url) {
        const rawURL = (app.url || "").trim();
        if (!rawURL) errs[`Applications.[${index}].URL`] = "URL is required";
        else {
          const urlErr = ValidateURL(rawURL);
          if (urlErr) errs[`Applications.[${index}].URL`] = urlErr;
        }
      }
      if (!app.api_token) {
        errs[`Applications.[${index}].APIToken`] = "API Token is required";
      }
      // Remote error (overrides local message if present)
      if (remoteTokenErrors[index]) {
        errs[`Applications.[${index}].APIToken`] = remoteTokenErrors[index] || "Connection failed";
      }
    });

    return errs;
  }, [apps, remoteTokenErrors]);

  // Emit errors if changed
  useEffect(() => {
    if (!errorsUpdate) return;
    const serialized = JSON.stringify(errors);
    if (serialized === prevErrorsRef.current) return;
    prevErrorsRef.current = serialized;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  // ----- Mutators -----
  const setApps = (next: AppConfigSonarrRadarrApp[]) => onChange("applications", next);

  const addApp = () => {
    if (!editing) return;
    const type = newAppType as (typeof SR_TYPES)[number];
    let newEntry: AppConfigSonarrRadarrApp;
    if (type === "Sonarr") {
      newEntry = { type: "Sonarr", library: "", url: "", api_token: "" };
    } else {
      newEntry = { type: "Radarr", library: "", url: "", api_token: "" };
    }
    setApps([...apps, newEntry]);
  };

  const removeApp = (idx: number) => {
    if (!editing) return;
    const next = apps.slice();
    next.splice(idx, 1);
    setApps(next);
  };

  const updateApp = <K extends keyof AppConfigSonarrRadarrApp>(
    idx: number,
    field: K,
    value: AppConfigSonarrRadarrApp[K]
  ) => {
    if (!editing) return;
    const next = apps.slice();
    next[idx] = { ...next[idx], [field]: value };
    setApps(next);
  };

  const runRemoteValidation = useCallback(
    async (idx: number, showToast = true) => {
      const app = apps[idx];
      if (!app || !app.url || !app.api_token) return;

      // Set to unknown while testing
      setAppConnectionStatus((s) => ({
        ...s,
        [idx]: { status: "unknown", color: GetConnectionColor("unknown") },
      }));
      const connectionKey = `${app.url}|${app.api_token}`;
      setCheckingConnections((n) => n + 1);
      setTestingApps((s) => ({ ...s, [idx]: true }));

      try {
        const start = Date.now();
        const { ok, message } = await ValidateSonarrRadarrInfo(app, showToast);
        const elapsed = Date.now() - start;
        const minDelay = 400; // milliseconds

        if (elapsed < minDelay) {
          await new Promise((resolve) => setTimeout(resolve, minDelay - elapsed));
        }

        if (ok) {
          setRemoteTokenErrors((s) => ({ ...s, [idx]: null }));
          setAppConnectionStatus((s) => ({ ...s, [idx]: { status: "ok", color: GetConnectionColor("ok") } }));
          setVerifiedConnections((prev) => new Set(prev).add(connectionKey));
        } else {
          setRemoteTokenErrors((s) => ({ ...s, [idx]: message || "Connection failed" }));
          setAppConnectionStatus((s) => ({
            ...s,
            [idx]: { status: "error", color: GetConnectionColor("error") },
          }));
        }
      } catch {
        setRemoteTokenErrors((s) => ({ ...s, [idx]: "Connection failed" }));
        setAppConnectionStatus((s) => ({
          ...s,
          [idx]: { status: "error", color: GetConnectionColor("error") },
        }));
      }
      setCheckingConnections((n) => n - 1);
      setTestingApps((s) => ({ ...s, [idx]: false }));
    },
    [apps]
  );

  // Report whether every added app's connection has been checked and works
  useEffect(() => {
    const addedApps = apps.filter((app) => app.url?.trim() || app.api_token?.trim());
    const verified = addedApps.every((app) => verifiedConnections.has(`${app.url}|${app.api_token}`));
    onConnectionVerifiedChange?.(verified && checkingConnections === 0, checkingConnections > 0);
  }, [apps, verifiedConnections, checkingConnections, onConnectionVerifiedChange]);

  useEffect(() => {
    if (configAlreadyLoaded && !hasRunInitialValidation.current) {
      // Run remote validation for all apps that have URL and APIKey set
      apps.forEach((app, idx) => {
        if (app.url && app.api_token) {
          // Delay slightly to allow UI to settle
          setTimeout(() => {
            runRemoteValidation(idx, false);
          }, 200 * idx);
        }
      });
      hasRunInitialValidation.current = true;
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [configAlreadyLoaded, runRemoteValidation]);

  // ----- Render -----
  if (libraries.length === 0) {
    return (
      <PreferenceCard
        icon={Clapperboard}
        title="Sonarr & Radarr"
        description="No media server libraries found. Set up your media server first."
        invalid
      />
    );
  }

  return (
    <div className="space-y-4">
      {apps.map((app, idx) => {
        const appDirty = dirtyFields.applications?.[idx] as
          Partial<{ type: boolean; library: boolean; url: boolean; api_token: boolean }> | undefined;
        const appErrorEntries = Object.entries(errors).filter(([k]) => k.startsWith(`Applications.[${idx}]`));
        const fieldError = (suffix: string) => appErrorEntries.find(([k]) => k.endsWith(suffix))?.[1];
        const statusObj = appConnectionStatus[idx] || { status: "unknown", color: "gray-500" };
        const defaultPort = app.type === "Sonarr" ? "8989" : "7878";
        return (
          <PreferenceCard
            key={idx}
            icon={app.type === "Sonarr" ? Tv : Film}
            title={app.type}
            status={<ConnectionStatus status={statusObj.status} checking={!!testingApps[idx]} />}
            invalid={appErrorEntries.length > 0}
            highlighted={!!appDirty && Object.values(appDirty).some(Boolean)}
            action={
              <>
                {(app.url || app.api_token) && (
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={!app.url || !app.api_token || !!testingApps[idx]}
                    onClick={() => runRemoteValidation(idx)}
                    className="cursor-pointer"
                  >
                    {testingApps[idx] ? "Testing..." : "Test Connection"}
                  </Button>
                )}
                {editing && (
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => removeApp(idx)}
                    aria-label={`Remove ${app.type}`}
                    title={`Remove ${app.type}`}
                    className="h-8 w-8 cursor-pointer text-muted-foreground hover:bg-red-500/10 hover:text-red-500"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                )}
              </>
            }
          >
            <PreferenceRow
              label="Library"
              htmlFor={`sr-library-${idx}`}
              dirty={appDirty?.library}
              error={fieldError("Library")}
              stackOnPhones
            >
              <Select disabled={!editing} value={app.library || ""} onValueChange={(v) => updateApp(idx, "library", v)}>
                <SelectTrigger
                  id={`sr-library-${idx}`}
                  className={cn(
                    "w-full cursor-pointer sm:w-52",
                    !app.library && "text-muted-foreground",
                    appDirty?.library && "border-amber-500"
                  )}
                >
                  <SelectValue placeholder="Select library" />
                </SelectTrigger>
                <SelectContent>
                  {libraries.map((lib) => (
                    <SelectItem key={lib.title} value={lib.title} className="cursor-pointer">
                      {lib.title}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </PreferenceRow>

            <PreferenceRow
              label="URL"
              help={`Like https://${app.type.toLowerCase()}.example.com or http://192.168.1.10:${defaultPort}. It needs http:// or https://, and an IP address needs a port.`}
              htmlFor={`sr-url-${idx}`}
              dirty={appDirty?.url}
              error={fieldError(".URL")}
              stacked
            >
              <Input
                id={`sr-url-${idx}`}
                disabled={!editing}
                placeholder={`http://${app.type.toLowerCase()}:${defaultPort}`}
                value={app.url || ""}
                onChange={(e) => updateApp(idx, "url", e.target.value)}
                className={cn(appDirty?.url && "border-amber-500")}
              />
            </PreferenceRow>

            <PreferenceRow
              label="API Key"
              help={`Found in ${app.type} under Settings, General.`}
              htmlFor={`sr-api-key-${idx}`}
              dirty={appDirty?.api_token}
              error={fieldError(".APIToken")}
              stacked
            >
              <Input
                id={`sr-api-key-${idx}`}
                disabled={!editing}
                placeholder="API Key"
                value={app.api_token || ""}
                onChange={(e) => updateApp(idx, "api_token", e.target.value)}
                onBlur={() => {
                  runRemoteValidation(idx);
                }}
                className={cn(appDirty?.api_token && "border-amber-500")}
              />
            </PreferenceRow>
          </PreferenceCard>
        );
      })}

      {editing && (
        <PreferenceAddBar label={apps.length === 0 ? "No Sonarr or Radarr yet" : "Add another"}>
          <Select value={newAppType} onValueChange={(v) => setNewAppType(v)}>
            <SelectTrigger className="h-8 w-32 cursor-pointer" aria-label="Type to add">
              <SelectValue placeholder="Type" />
            </SelectTrigger>
            <SelectContent>
              {SR_TYPES.map((sr) => (
                <SelectItem key={sr} value={sr} className="cursor-pointer">
                  {sr}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button type="button" variant="outline" size="sm" onClick={addApp} className="cursor-pointer">
            <Plus className="h-4 w-4" />
            Add
          </Button>
        </PreferenceAddBar>
      )}
    </div>
  );
};
