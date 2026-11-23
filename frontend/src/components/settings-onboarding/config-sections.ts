import type { AppConfigSection } from "@/services/config/update-section";
import {
  Bell,
  Clapperboard,
  DatabaseBackup,
  Film,
  ImageIcon,
  ScrollText,
  Server,
  ServerCog,
  ShieldCheck,
  Tags,
  UserCog,
  Wrench,
} from "lucide-react";

import type React from "react";

import { MediuxLogoIcon } from "@/components/shared/mediux-logo-icon";

export interface ConfigSectionInfo {
  id: string;
  label: string;
  description: string;
  icon: React.ComponentType<{ className?: string }>;
  configSection?: AppConfigSection; // Config section the settings are saved to
}

// The sections of the config, shown in Settings and during setup
export const CONFIG_SECTIONS = {
  mediux: {
    id: "mediux",
    label: "MediUX",
    description: "Your MediUX account and the quality of downloaded images.",
    icon: MediuxLogoIcon,
    configSection: "mediux",
  },
  mediaServer: {
    id: "media-server",
    label: "Media Servers",
    description: "Your main Media Server, and any other Media Servers aura should apply images to.",
    icon: Server,
    configSection: "media_server",
  },
  otherMediaServers: {
    id: "other-media-servers",
    label: "Other Media Servers",
    description: "Other media servers aura also applies images to. Only the main media server saves images locally.",
    icon: ServerCog,
    configSection: "media_servers",
  },
  sonarrRadarr: {
    id: "sonarr-radarr",
    label: "Sonarr & Radarr",
    description: "Sonarr and Radarr instances, used for tags.",
    icon: Clapperboard,
    configSection: "sonarr_radarr",
  },
  tmdb: {
    id: "tmdb",
    label: "TMDB",
    description: "Optional. Finds TMDB IDs for items the media server only has a TVDB ID for.",
    icon: Film,
    configSection: "tmdb",
  },
  authentication: {
    id: "authentication",
    label: "Authentication",
    description: "Password and Single Sign-On login, and the API key for integrations.",
    icon: ShieldCheck,
    configSection: "auth",
  },
  images: {
    id: "images",
    label: "Images",
    description: "Image caching, and saving images next to your media.",
    icon: ImageIcon,
    configSection: "images",
  },
  labelsAndTags: {
    id: "labels-and-tags",
    label: "Labels & Tags",
    description: "Labels and tags added to or removed from items when images are applied.",
    icon: Tags,
    configSection: "labels_and_tags",
  },
  notifications: {
    id: "notifications",
    label: "Notifications",
    description: "Where aura sends notifications, and what they say.",
    icon: Bell,
    configSection: "notifications",
  },
  logging: {
    id: "logging",
    label: "Logging",
    description: "How much aura logs, and the log files.",
    icon: ScrollText,
    configSection: "logging",
  },
  userPreferences: {
    id: "user-preferences",
    label: "User Preferences",
    description: "Download defaults and display options, saved for every device.",
    icon: UserCog,
  },
  backups: {
    id: "backups",
    label: "Backups",
    description: "Backups of the database, with your settings and saved sets.",
    icon: DatabaseBackup,
    configSection: "backups",
  },
  advanced: {
    id: "advanced",
    label: "Advanced",
    description: "Export or import your configuration, and help with troubleshooting.",
    icon: Wrench,
  },
} as const satisfies Record<string, ConfigSectionInfo>;

export type ConfigSectionId = (typeof CONFIG_SECTIONS)[keyof typeof CONFIG_SECTIONS]["id"];

// sectionLabel returns the name of a section from its id
export const sectionLabel = (sectionId: string): string =>
  Object.values(CONFIG_SECTIONS).find((section) => section.id === sectionId)?.label ?? sectionId;
