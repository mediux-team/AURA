"use client";

import { ReturnErrorMessage } from "@/services/api-error-return";
import { DeleteTempImages } from "@/services/images/api-images-actions";
import { FolderDown, ImageIcon } from "lucide-react";
import { toast } from "sonner";

import React, { useEffect, useRef } from "react";

import { PreferenceCard, PreferenceRow, PreferenceSwitch } from "@/components/settings-onboarding/preference-card";
import { ConfirmDestructiveDialogActionButton } from "@/components/shared/dialog-destructive-action";
import { VariablePicker, insertAtCursor } from "@/components/shared/variable-picker";
import { Input } from "@/components/ui/input";

import { cn } from "@/lib/cn";

import type { AppConfigImageNameTemplates, AppConfigImages } from "@/types/config/config";

// File names for each image type
const NAME_TEMPLATE_FIELDS: { key: keyof AppConfigImageNameTemplates; label: string }[] = [
  { key: "poster", label: "Poster" },
  { key: "backdrop", label: "Backdrop" },
  { key: "season_poster", label: "Season Poster" },
  { key: "special_season_poster", label: "Specials Season Poster" },
  { key: "titlecard", label: "Title Card" },
];

const EMPTY_NAME_TEMPLATES: AppConfigImageNameTemplates = {
  poster: "",
  backdrop: "",
  season_poster: "",
  special_season_poster: "",
  titlecard: "",
};

// nameTemplateProblem is why a template uses the standard name instead, or empty when it's fine
const nameTemplateProblem = (template: string, variables: string[]) => {
  const unknown = (template.match(/\{\{[^}]*\}\}/g) ?? []).filter((v) => !variables.includes(v));
  if (unknown.length > 0) return `Unknown ${unknown.length === 1 ? "variable" : "variables"}: ${unknown.join(", ")}`;
  if (template.split("/").includes("..")) return "Can't use .. in a file name";
  return "";
};

interface ConfigSectionImagesProps {
  value: AppConfigImages;
  editing: boolean;
  showActions?: boolean; // Show actions hidden while editing, as Settings is always editable
  dirtyFields?: {
    cache_images?: { enabled?: boolean };
    save_images_locally?: {
      enabled?: boolean;
      path?: boolean;
      running_on_windows?: boolean;
    };
  };
  onChange: <K extends keyof AppConfigImages, F extends keyof AppConfigImages[K]>(
    group: K,
    field: F,
    value: AppConfigImages[K][F]
  ) => void;
  errorsUpdate?: (errors: Partial<Record<keyof AppConfigImages, string>>) => void;
  mediaServerType?: string;
  imageNameOptions?: ImageNameOptions | null; // The file name variables and standard names, from aura
}

export interface ImageNameOptions {
  variables: string[];
  defaults: AppConfigImageNameTemplates;
}

export const ConfigSectionImages: React.FC<ConfigSectionImagesProps> = ({
  value,
  editing,
  showActions = false,
  dirtyFields = {},
  onChange,
  errorsUpdate,
  imageNameOptions,
}) => {
  const prevErrorsRef = useRef<string>("{}");
  const nameInputRefs = useRef<Partial<Record<keyof AppConfigImageNameTemplates, HTMLInputElement | null>>>({});

  // insertNameVariable puts the variable at the cursor of the file name, or at the end
  const insertNameVariable = (key: keyof AppConfigImageNameTemplates, variable: string) => {
    const templates = value.save_images_locally.name_templates ?? EMPTY_NAME_TEMPLATES;
    onChange("save_images_locally", "name_templates", {
      ...templates,
      [key]: insertAtCursor(nameInputRefs.current[key], templates[key] ?? "", variable),
    });
  };

  const clearTempImagesFolder = async () => {
    try {
      const response = await DeleteTempImages();
      if (response.status === "error") {
        toast.error(response.error?.message || "Failed to clear temp images folder");
        return;
      }
      toast.success(response.data?.message || "Temp images folder cleared successfully");
    } catch (error) {
      const errorResponse = ReturnErrorMessage<void>(error);
      toast.error(errorResponse.error?.message || "An unexpected error occurred");
    }
  };

  const errors = React.useMemo<Partial<Record<keyof AppConfigImages, string>>>(() => {
    const errs: Partial<Record<keyof AppConfigImages, string>> = {};

    return errs;
  }, []);

  // Emit errors upward
  useEffect(() => {
    if (!errorsUpdate) return;
    const serialized = JSON.stringify(errors);
    if (serialized === prevErrorsRef.current) return;
    prevErrorsRef.current = serialized;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  const saveLocally = !!value.save_images_locally.enabled;
  const nameTemplates = value.save_images_locally.name_templates ?? EMPTY_NAME_TEMPLATES;

  return (
    <div className="space-y-5">
      <PreferenceCard
        icon={ImageIcon}
        title="Image Cache"
        action={
          !(editing && !showActions) && (
            <ConfirmDestructiveDialogActionButton
              onConfirm={clearTempImagesFolder}
              title="Clear Temp Images Folder?"
              description="This will permanently delete all temporary images. Are you sure you want to continue?"
              confirmText="Yes, Clear Images"
              cancelText="Cancel"
              variant="outline"
              size="sm"
              className="cursor-pointer text-destructive hover:text-red-500"
            >
              Clear Temp Images
            </ConfirmDestructiveDialogActionButton>
          )
        }
      >
        <PreferenceSwitch
          label="Cache Images"
          description="Keep downloaded images, so pages load faster."
          checked={value.cache_images.enabled}
          onCheckedChange={(v) => onChange("cache_images", "enabled", v)}
          disabled={!editing}
          dirty={dirtyFields.cache_images?.enabled}
        />
      </PreferenceCard>

      <PreferenceCard icon={FolderDown} title="Local Files">
        <PreferenceSwitch
          label="Save Images Locally"
          description="Images are saved next to your media, or in the Path folder."
          help="aura needs access to those folders."
          checked={saveLocally}
          onCheckedChange={(v) => onChange("save_images_locally", "enabled", v)}
          disabled={!editing}
          dirty={dirtyFields.save_images_locally?.enabled}
        />

        {saveLocally && (
          <PreferenceRow
            label="Path"
            description="Leave it blank to save images next to your media."
            htmlFor="images-save-path"
            dirty={dirtyFields.save_images_locally?.path}
            stacked
          >
            <Input
              id="images-save-path"
              type="text"
              disabled={!editing}
              value={value.save_images_locally.path || ""}
              onChange={(e) => onChange("save_images_locally", "path", e.target.value)}
              className={cn(
                "font-mono text-xs sm:text-sm",
                dirtyFields.save_images_locally?.path && "border-amber-500"
              )}
              placeholder="/path/to/images"
            />
          </PreferenceRow>
        )}

        {saveLocally && (
          <PreferenceSwitch
            label="Running on Windows"
            help={
              <>
                Turn on if your media server runs on Windows. Its paths (like{" "}
                <span className="font-mono">C:\Movies</span>) are changed to paths aura can use (like{" "}
                <span className="font-mono">/C/Movies</span>), so mount those in the aura container.
              </>
            }
            checked={!!value.save_images_locally.running_on_windows}
            onCheckedChange={(v) => onChange("save_images_locally", "running_on_windows", v)}
            disabled={!editing}
            dirty={dirtyFields.save_images_locally?.running_on_windows}
          />
        )}

        {saveLocally && (
          <PreferenceRow
            label="File Names"
            description="An empty name uses the standard name."
            help="The name of each saved image, the extension is added for you. The standard names work with every media server. Use / for folders, and start with / to place the file in the Path folder instead of next to the media. An empty name uses the standard name. Use the + button to add in variables."
            stacked
          >
            <div className="space-y-3">
              {NAME_TEMPLATE_FIELDS.map((field) => {
                const template = nameTemplates[field.key] ?? "";
                const problem = imageNameOptions ? nameTemplateProblem(template, imageNameOptions.variables) : "";
                return (
                  <div key={field.key} className="space-y-1">
                    <label htmlFor={`name-template-${field.key}`} className="text-xs font-medium text-muted-foreground">
                      {field.label}
                    </label>
                    <div className="flex items-center gap-2">
                      <VariablePicker
                        variables={imageNameOptions?.variables ?? []}
                        disabled={!editing}
                        label={`the ${field.label} file name`}
                        onPick={(variable) => insertNameVariable(field.key, variable)}
                      />
                      <Input
                        id={`name-template-${field.key}`}
                        ref={(el) => {
                          nameInputRefs.current[field.key] = el;
                        }}
                        disabled={!editing}
                        value={template}
                        placeholder={imageNameOptions?.defaults[field.key]}
                        onChange={(e) =>
                          onChange("save_images_locally", "name_templates", {
                            ...nameTemplates,
                            [field.key]: e.target.value,
                          })
                        }
                        className="h-8 font-mono text-xs sm:h-9 sm:text-sm"
                      />
                    </div>
                    {problem && <p className="text-xs text-red-500">{problem}, the standard name is used.</p>}
                  </div>
                );
              })}
            </div>
          </PreferenceRow>
        )}
      </PreferenceCard>
    </div>
  );
};
