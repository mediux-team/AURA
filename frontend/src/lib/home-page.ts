// The pages aura can open on, the same as HomePages in aura
export const HOME_PAGE_OPTIONS = [
  { value: "dashboard", label: "Dashboard", href: "/dashboard" },
  { value: "media_items", label: "Media Items", href: "/media-items" },
  { value: "collections", label: "Collections", href: "/collections" },
  { value: "saved_sets", label: "Saved Items", href: "/saved-items" },
  { value: "settings", label: "Settings", href: "/settings" },
  { value: "logs", label: "Logs", href: "/logs" },
  { value: "jobs", label: "Jobs", href: "/jobs" },
] as const;

export type HomePage = (typeof HOME_PAGE_OPTIONS)[number]["value"];

export const DEFAULT_HOME_PAGE: HomePage = "dashboard";

export const isHomePage = (value: unknown): value is HomePage =>
  HOME_PAGE_OPTIONS.some((option) => option.value === value);
