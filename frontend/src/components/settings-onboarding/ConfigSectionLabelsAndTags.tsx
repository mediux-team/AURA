"use client";

import { Film, Plus, Tags, Trash2, Tv, X } from "lucide-react";

import React, { useEffect, useRef, useState } from "react";

import {
  PreferenceAddBar,
  PreferenceBlock,
  PreferenceCard,
  PreferenceRow,
  PreferenceSwitch,
} from "@/components/settings-onboarding/preference-card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";

import { cn } from "@/lib/cn";

import type { AppConfigLabelsAndTags, AppConfigLabelsAndTagsApplication } from "@/types/config/config";

interface ConfigSectionLabelsAndTagsProps {
  value: AppConfigLabelsAndTags;
  editing: boolean;
  dirtyFields?: {
    applications?: Array<
      Partial<
        Record<
          string,
          | boolean
          | {
              enabled?: boolean;
              add?: boolean;
              remove?: boolean;
              add_label_tag_for_selected_types?: boolean;
            }
        >
      >
    >;
    remove_overlay_label_only_on_poster_download?: boolean;
  };
  onChange: <K extends keyof AppConfigLabelsAndTags>(field: K, value: AppConfigLabelsAndTags[K]) => void;
  errorsUpdate?: (errors: Record<string, string>) => void;
  mediaServerType?: string;
  srOptions?: string[];
}

export const ConfigSectionLabelsAndTags: React.FC<ConfigSectionLabelsAndTagsProps> = ({
  value,
  editing,
  dirtyFields = {},
  onChange,
  errorsUpdate,
  mediaServerType,
  srOptions,
}) => {
  const prevErrorsRef = useRef<string>("");

  const APPLICATION_TYPES = React.useMemo(() => {
    let appTypes = [];
    if (mediaServerType === "Plex") {
      appTypes.push("Plex");
    }
    if (Array.isArray(srOptions) && srOptions.length > 0) {
      appTypes = appTypes.concat(srOptions);
    }
    return appTypes;
  }, [mediaServerType, srOptions]);

  const [newApplicationType, setNewApplicationType] = useState(APPLICATION_TYPES[0] || "");

  const applications = React.useMemo(
    () => (Array.isArray(value.applications) ? value.applications : []),
    [value.applications]
  );

  // ----- Validation -----
  const errors = React.useMemo(() => {
    const errs: Record<string, string> = {};

    applications.forEach((app, idx) => {
      const addLabels = Array.isArray(app.add) ? app.add : [];
      const removeLabels = Array.isArray(app.remove) ? app.remove : [];
      const orLabelTag = app.application === "Plex" ? "Label" : "Tag";
      if (app.enabled && addLabels.length === 0 && removeLabels.length === 0) {
        errs[`Applications.[${idx}]`] = `At least one ${orLabelTag.toLowerCase()} to add or remove must be specified.`;
      }
      const intersection = addLabels.filter((label) => removeLabels.includes(label));
      if (intersection.length > 0) {
        errs[`Applications.[${idx}]`] = `${orLabelTag} cannot be in both Add and Remove: ${intersection.join(", ")}`;
      }
    });

    return errs;
  }, [applications]);

  useEffect(() => {
    if (!errorsUpdate) return;
    const serialized = JSON.stringify(errors);
    if (serialized === prevErrorsRef.current) return;
    prevErrorsRef.current = serialized;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  // ----- Mutators -----
  const setApplications = (apps: AppConfigLabelsAndTagsApplication[]) => onChange("applications", apps);
  const providerExists = applications.some((app) => app.application === newApplicationType);

  const addApplication = () => {
    if (!editing || providerExists) return;
    const type = newApplicationType;
    let newEntry: AppConfigLabelsAndTagsApplication;
    if (type === "Plex") {
      newEntry = {
        application: "Plex",
        enabled: true,
        add: [],
        remove: [],
        add_label_tag_for_selected_types: false,
      };
    } else if (Array.isArray(srOptions) && srOptions.includes(type)) {
      newEntry = {
        application: type,
        enabled: true,
        add: [],
        remove: [],
        add_label_tag_for_selected_types: false,
      };
    }
    setApplications([...applications, newEntry!]);
  };

  useEffect(() => {
    const usedTypes = applications.map((app) => app.application);
    const nextAvailable = APPLICATION_TYPES.find((type) => !usedTypes.includes(type)) || "";
    setNewApplicationType(nextAvailable);
  }, [APPLICATION_TYPES, applications]);

  const removeApplication = (index: number) => {
    if (!editing) return;
    const apps = [...applications];
    apps.splice(index, 1);
    setApplications(apps);
  };

  const updateEnabled = (index: number, enabled: boolean) => {
    const next = applications.slice();
    next[index] = { ...next[index], enabled: enabled };
    setApplications(next);
  };

  const updateApplication = <K extends keyof AppConfigLabelsAndTagsApplication>(
    index: number,
    field: K,
    val: AppConfigLabelsAndTagsApplication[K]
  ) => {
    const next = applications.slice();
    next[index] = { ...next[index], [field]: val };
    setApplications(next);
  };

  const availableTypes = APPLICATION_TYPES.filter((p) => !applications.some((app) => app.application === p));

  if (!mediaServerType && (!srOptions || srOptions.length === 0)) {
    return (
      <PreferenceCard
        icon={Tags}
        title="Labels & Tags"
        description="Set up a media server, or at least one Sonarr or Radarr, to use Labels & Tags."
        invalid
      />
    );
  }

  return (
    <div className="space-y-4">
      {applications.map((app, idx) => {
        const appDirty = dirtyFields.applications?.[idx] as
          | Partial<{ enabled?: boolean; add?: boolean; remove?: boolean; add_label_tag_for_selected_types?: boolean }>
          | undefined;
        const appError = errors[`Applications.[${idx}]`];
        const addLabels = Array.isArray(app.add) ? app.add : [];
        const removeLabels = Array.isArray(app.remove) ? app.remove : [];
        const orLabelTag = app.application === "Plex" ? "Labels" : "Tags";
        const noun = orLabelTag.toLowerCase();
        // Sonarr and Radarr tags are lowercase
        const lowercase = ["Sonarr", "Radarr"].includes(app.application);
        return (
          <PreferenceCard
            key={idx}
            icon={app.application === "Sonarr" ? Tv : app.application === "Radarr" ? Film : Tags}
            logo={app.application === "Plex" ? "/plex-logo.svg" : undefined}
            title={app.application}
            invalid={!!appError}
            highlighted={!!appDirty && Object.values(appDirty).some(Boolean)}
            action={
              <>
                <label
                  htmlFor={`labels-enabled-${idx}`}
                  className="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground"
                >
                  Enabled
                  <Switch
                    id={`labels-enabled-${idx}`}
                    disabled={!editing}
                    checked={app.enabled}
                    onCheckedChange={(v) => updateEnabled(idx, v)}
                    className="cursor-pointer"
                  />
                </label>
                {editing && (
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => removeApplication(idx)}
                    aria-label={`Remove ${app.application}`}
                    title={`Remove ${app.application}`}
                    className="h-8 w-8 cursor-pointer text-muted-foreground hover:bg-red-500/10 hover:text-red-500"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                )}
              </>
            }
          >
            <PreferenceRow label={`Add ${orLabelTag}`} dirty={appDirty?.add} stacked>
              <LabelListEditor
                labels={addLabels}
                tone="add"
                placeholder={`Add ${noun}...`}
                emptyText={`No ${noun} to add`}
                editing={editing}
                lowercase={lowercase}
                onChange={(labels) => updateApplication(idx, "add", labels)}
              />
            </PreferenceRow>

            <PreferenceSwitch
              label={`Add ${noun} for selected image types`}
              help={
                <>
                  Also add one for each image type downloaded, like <span className="font-mono">aura-poster</span> and{" "}
                  <span className="font-mono">aura-backdrop</span>, so you can see which images aura applied.
                </>
              }
              checked={app.add_label_tag_for_selected_types || false}
              onCheckedChange={(v) => updateApplication(idx, "add_label_tag_for_selected_types", v)}
              disabled={!editing}
              dirty={appDirty?.add_label_tag_for_selected_types}
            />

            <PreferenceRow label={`Remove ${orLabelTag}`} dirty={appDirty?.remove} stacked>
              <LabelListEditor
                labels={removeLabels}
                tone="remove"
                placeholder={`Remove ${noun}...`}
                emptyText={`No ${noun} to remove`}
                editing={editing}
                lowercase={lowercase}
                onChange={(labels) => updateApplication(idx, "remove", labels)}
              />
            </PreferenceRow>

            {/* With "Overlay" in Plex's Remove list, it can be removed only when a poster is downloaded, so Kometa applies its overlays again */}
            {app.application === "Plex" && removeLabels.includes("Overlay") && (
              <PreferenceSwitch
                label='Remove "Overlay" label only on poster download'
                help="Only remove the Overlay label when aura downloads a poster, so Kometa applies its overlays to the new poster. Turn this on if Overlay is in your Remove list."
                checked={value.remove_overlay_label_only_on_poster_download || false}
                onCheckedChange={(v) => onChange("remove_overlay_label_only_on_poster_download", v)}
                disabled={!editing}
                dirty={dirtyFields.remove_overlay_label_only_on_poster_download}
              />
            )}

            {appError && (
              <PreferenceBlock className="py-3">
                <p className="text-xs text-red-500">{appError}</p>
              </PreferenceBlock>
            )}
          </PreferenceCard>
        );
      })}

      {editing && availableTypes.length > 0 && (
        <PreferenceAddBar label={applications.length === 0 ? "No labels or tags yet" : "Add another"}>
          <Select value={newApplicationType} onValueChange={(v) => setNewApplicationType(v)}>
            <SelectTrigger className="h-8 w-32 cursor-pointer" aria-label="Application to add">
              <SelectValue placeholder="Type" />
            </SelectTrigger>
            <SelectContent>
              {availableTypes.map((p) => (
                <SelectItem key={p} value={p} className="cursor-pointer">
                  {p}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={addApplication}
            disabled={providerExists}
            className="cursor-pointer"
          >
            <Plus className="h-4 w-4" />
            Add
          </Button>
        </PreferenceAddBar>
      )}
    </div>
  );
};

// LabelListEditor shows the labels or tags as chips, with a field to add more
function LabelListEditor({
  labels,
  tone,
  placeholder,
  emptyText,
  editing,
  lowercase,
  onChange,
}: {
  labels: string[];
  tone: "add" | "remove";
  placeholder: string;
  emptyText: string;
  editing: boolean;
  lowercase: boolean;
  onChange: (labels: string[]) => void;
}) {
  const [text, setText] = useState("");

  const addLabel = () => {
    const label = lowercase ? text.trim().toLowerCase() : text.trim();
    if (label && !labels.includes(label)) onChange([...labels, label]);
    setText("");
  };

  return (
    <div className="flex flex-wrap items-center gap-2">
      {labels.length === 0 && (
        <span className="inline-flex h-7 items-center rounded-full border border-dashed px-3 text-xs text-muted-foreground">
          {emptyText}
        </span>
      )}
      {labels.map((label) => (
        <button
          type="button"
          key={label}
          disabled={!editing}
          onClick={() => onChange(labels.filter((l) => l !== label))}
          title={editing ? `Remove ${label}` : label}
          className={cn(
            "group inline-flex h-7 items-center gap-1 rounded-full px-3 text-xs ring-1 ring-inset transition-colors",
            tone === "add"
              ? "bg-green-500/10 text-green-700 ring-green-500/30 dark:text-green-400"
              : "bg-red-500/10 text-red-700 ring-red-500/30 dark:text-red-400",
            editing && "cursor-pointer hover:bg-red-500/20 hover:text-red-600 hover:ring-red-500/50"
          )}
        >
          {label}
          {editing && <X className="h-3 w-3 opacity-50 group-hover:opacity-100" />}
        </button>
      ))}
      {editing && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            addLabel();
          }}
          className="flex items-center gap-1"
        >
          <Input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={placeholder}
            className="h-7 w-36 text-xs"
          />
          <Button
            type="submit"
            variant="outline"
            size="icon"
            className="h-7 w-7 cursor-pointer"
            title={placeholder.replace("...", "")}
            disabled={!text.trim()}
          >
            <Plus className="h-4 w-4" />
          </Button>
        </form>
      )}
    </div>
  );
}
