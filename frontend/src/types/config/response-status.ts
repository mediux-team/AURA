import type { AppConfig } from "@/types/config/config";
import type { LibrarySectionBase } from "@/types/media-and-posters/media-item-and-library";

export interface AppStatusResponse {
  config_loaded: boolean;
  config_valid: boolean;
  needs_setup: boolean;
  current_setup: AppConfig;
  media_server_name?: string;
  mediux_site_link?: string;
  app_fully_loaded: boolean;
  app_version: string;
  app_loading_step: string;
  api_key_configured: boolean;
  auth_disabled_by_env?: boolean; // AURA_DISABLE_AUTH has turned off authentication
  setup_code_required?: boolean; // The setup code must be entered first
  config_has_errors?: boolean; // The required settings are entered, but have errors
  server_time_zone?: string; // The server's IANA time zone, dates are shown in it
  has_collections?: boolean; // Whether the media server has any collections, they're hidden without
  libraries?: LibrarySectionBase[] | null; // The main media server's libraries, with whether each has movies or shows
}
