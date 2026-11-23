"use client";

import { Film } from "lucide-react";

import React from "react";

import { PreferenceCard, PreferenceRow } from "@/components/settings-onboarding/preference-card";
import { Input } from "@/components/ui/input";

import { cn } from "@/lib/cn";

import type { AppConfigTMDB } from "@/types/config/config";

interface ConfigSectionTMDBProps {
  value: AppConfigTMDB;
  editing: boolean;
  dirtyFields?: Partial<Record<keyof AppConfigTMDB, boolean>>;
  onChange: <K extends keyof AppConfigTMDB>(field: K, value: AppConfigTMDB[K]) => void;
}

export const ConfigSectionTMDB: React.FC<ConfigSectionTMDBProps> = ({ value, editing, dirtyFields = {}, onChange }) => (
  <PreferenceCard icon={Film} title="TMDB">
    <PreferenceRow
      label="Token"
      help="Optional. aura only uses it to find an item's TMDB ID from its TVDB ID, when the media server doesn't have the TMDB ID. Use the API Read Access Token or the API Key from your TMDB account's API settings."
      htmlFor="tmdb-token"
      dirty={dirtyFields.api_token}
      stacked
    >
      <Input
        id="tmdb-token"
        disabled={!editing}
        placeholder="TMDB API Read Access Token (optional)"
        value={value.api_token}
        onChange={(e) => onChange("api_token", e.target.value)}
        className={cn(dirtyFields.api_token && "border-amber-500")}
      />
    </PreferenceRow>
  </PreferenceCard>
);
