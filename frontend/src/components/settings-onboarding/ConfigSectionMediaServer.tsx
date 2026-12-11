import { withoutEmptyFieldErrors } from "@/helper/validation/empty-field-errors";
import { ValidateURL } from "@/helper/validation/validate-url";
import { GetLibrarySectionOptions } from "@/services/mediaserver/get-library-section-options";
import type { PlexServersResponse } from "@/services/mediaserver/plex";
import { CheckAuthStatusWithPlex, GetPlexPinAndID } from "@/services/mediaserver/plex";
import { ValidateMediaServerInfo } from "@/services/validation/mediaserver";
import { RefreshCcw, Server, X } from "lucide-react";

import React, { useCallback, useEffect, useRef, useState } from "react";

import type { ConfigConnectionStatus } from "@/components/settings-onboarding/ConfigSectionSonarrRadarr";
import {
  ConnectionStatus,
  PreferenceBlock,
  PreferenceCard,
  PreferenceRow,
  PreferenceSwitch,
} from "@/components/settings-onboarding/preference-card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectScrollDownButton,
  SelectScrollUpButton,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

import { cn } from "@/lib/cn";

import type { AppConfigMediaServer, AppConfigMediaServerLibrary } from "@/types/config/config";

interface ConfigSectionMediaServerProps {
  value: AppConfigMediaServer;
  editing: boolean;
  showActions?: boolean; // Show actions hidden while editing, as Settings is always editable
  hideEmptyFieldErrors?: boolean; // Don't turn the card red for empty fields during setup
  autoLoadLibraries?: boolean; // Load all libraries once connected, if none are added yet
  onConnectionVerifiedChange?: (verified: boolean, checking: boolean) => void; // Reports whether the connection has been checked and works
  configAlreadyLoaded: boolean;
  title?: string; // Card title
  description?: React.ReactNode; // Shown under the title
  badge?: string; // Badge shown next to the title
  headerActions?: React.ReactNode; // Buttons next to Test Connection
  highlighted?: boolean; // Show the border as changed
  className?: string;
  children?: React.ReactNode; // More rows at the end
  isMainServer?: boolean; // Options that only apply to the main media server are hidden for the other media servers
  showName?: boolean; // Show the name field
  dirtyFields?: Partial<Record<keyof AppConfigMediaServer, boolean>>;
  onChange: <K extends keyof AppConfigMediaServer>(field: K, value: AppConfigMediaServer[K]) => void;
  errorsUpdate?: (errors: Partial<Record<keyof AppConfigMediaServer, string>>) => void;
}

const SERVER_TYPES = ["Plex", "Emby", "Jellyfin", "Silo"];
// Logo of each media server type, shown in the type list
const SERVER_TYPE_ICONS: Record<string, string> = {
  Plex: "/plex-logo.svg",
  Emby: "/emby-logo.svg",
  Jellyfin: "/jellyfin-logo.svg",
  Silo: "/silo-logo.svg",
};
const USER_ID_REQUIRED_TYPES = new Set<string>(["Emby", "Jellyfin", "Silo"]);
const DEFAULT_PORTS: Record<string, string> = { Plex: "32400", Emby: "8096", Jellyfin: "8096", Silo: "8090" };

// Wait this long after the URL stops changing before checking the connection
const URL_CHECK_DELAY = 800; // milliseconds

// Silo uses a Profile ID instead of a User ID
const getUserIDLabel = (type: string) => (type === "Silo" ? "Profile ID" : "User ID");

export function GetConnectionColor(status: "unknown" | "ok" | "error"): "green-500" | "red-500" | "gray-500" {
  switch (status) {
    case "ok":
      return "green-500";
    case "error":
      return "red-500";
    default:
      return "gray-500";
  }
}

export const ConfigSectionMediaServer: React.FC<ConfigSectionMediaServerProps> = ({
  value,
  editing,
  showActions = false,
  hideEmptyFieldErrors = false,
  autoLoadLibraries = false,
  onConnectionVerifiedChange,
  configAlreadyLoaded,
  title = "Media Server",
  description,
  badge,
  headerActions,
  highlighted = false,
  className,
  children,
  isMainServer = true,
  showName = false,
  dirtyFields = {},
  onChange,
  errorsUpdate,
}) => {
  const prevErrorsRef = useRef<string>("");

  // Normalize libraries to array (avoid null errors)
  const libraries: AppConfigMediaServerLibrary[] = React.useMemo(
    () => (Array.isArray(value.libraries) ? value.libraries : []),
    [value.libraries]
  );

  useEffect(() => {
    if (!Array.isArray(value.libraries)) {
      onChange("libraries", [] as AppConfigMediaServerLibrary[]);
    }
  }, [onChange, value.libraries]);

  // Why the connection check failed, under Token when the token was rejected and under URL otherwise
  const [remoteError, setRemoteError] = useState<{ field: "url" | "api_token"; message: string } | null>(null);
  const [testingToken, setTestingToken] = useState(false);
  const [connectionStatus, setConnectionStatus] = useState<ConfigConnectionStatus>({
    status: "unknown",
    color: GetConnectionColor("unknown"),
  });

  // Plex Signin States
  const PLEX_CLIENT_ID = "aura";
  const PLEX_PRODUCT = "aura";
  const [plexID, setPlexID] = useState("");
  const [plexPIN, setPlexPIN] = useState("");
  const [plexConnectionsAvailable, setPlexConnectionsAvailable] = useState<PlexServersResponse[]>([]);
  const [plexOAuthWindow, setPlexOAuthWindow] = useState<Window | null>(null);
  const [signInWithPlex, setSignInWithPlex] = useState(false);

  const valueRef = React.useRef(value);
  React.useEffect(() => {
    valueRef.current = value;
  }, [value]);

  const [libraryFetchLoading, setLibraryFetchLoading] = useState(false);

  const typeNormalized = value.type.trim();
  const hasRunInitialValidation = useRef(false);

  const errors = React.useMemo<Partial<Record<keyof AppConfigMediaServer, string>>>(() => {
    const errs: Partial<Record<keyof AppConfigMediaServer, string>> = {};

    // Type
    if (!typeNormalized) errs.type = "Type is required.";
    else if (!SERVER_TYPES.includes(typeNormalized)) errs.type = "Unsupported type.";

    // URL
    if (!value.url.trim()) errs.url = "URL is required.";
    else {
      const urlErr = ValidateURL(value.url.trim());
      if (urlErr) errs.url = urlErr;
    }
    if (!errs.url && remoteError?.field === "url") errs.url = remoteError.message;

    // External URL, optional
    if (value.external_url?.trim()) {
      const externalErr = ValidateURL(value.external_url.trim());
      if (externalErr) errs.external_url = externalErr;
    }

    // Token
    if (!value.api_token.trim()) errs.api_token = "Token is required.";
    if (remoteError?.field === "api_token") errs.api_token = remoteError.message;

    // User ID requirement
    if (USER_ID_REQUIRED_TYPES.has(typeNormalized) && !value.user_id?.trim()) {
      errs.user_id = `${getUserIDLabel(typeNormalized)} should be set automatically after URL & Token are valid.`;
    }

    // Libraries
    if (libraries.length === 0) {
      errs.libraries = "Add at least one library.";
    } else {
      if (libraries.some((l) => !l.title?.trim())) errs.libraries = "Library names cannot be empty.";
      if (!errs.libraries) {
        const seen = new Set<string>();
        for (const l of libraries) {
          const n = (l.title || "").trim().toLowerCase();
          if (!n) continue;
          if (seen.has(n)) {
            errs.libraries = "Duplicate library names are not allowed.";
            break;
          }
          seen.add(n);
        }
      }
    }

    return errs;
  }, [typeNormalized, value.url, value.external_url, value.api_token, value.user_id, libraries, remoteError]);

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

  // Reset the connection error and status when URL or Token changes
  useEffect(() => {
    setRemoteError(null);
    setConnectionStatus({ status: "unknown", color: GetConnectionColor("unknown") });
  }, [value.api_token, value.url]);

  // Report whether the connection has been checked and works
  useEffect(() => {
    onConnectionVerifiedChange?.(connectionStatus.status === "ok" && !testingToken, testingToken);
  }, [connectionStatus.status, testingToken, onConnectionVerifiedChange]);

  // Check the connection when the URL changes, once typing stops.
  // In Settings, skip the first check as it was already checked on load.
  const isFirstURLCheck = useRef(true);
  const urlCheckTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => {
    const skipFirstCheck = isFirstURLCheck.current && showActions;
    isFirstURLCheck.current = false;
    if (skipFirstCheck) return;
    if (!editing || !value.url) return;
    urlCheckTimer.current = setTimeout(() => {
      urlCheckTimer.current = null;
      runRemoteValidation();
    }, URL_CHECK_DELAY);
    return () => {
      if (urlCheckTimer.current) clearTimeout(urlCheckTimer.current);
      urlCheckTimer.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [value.url]);

  // Leaving the URL field checks it right away instead of waiting
  const checkURLNow = () => {
    if (urlCheckTimer.current) clearTimeout(urlCheckTimer.current);
    urlCheckTimer.current = null;
    runRemoteValidation();
  };

  const latestCheck = useRef(0);
  const runRemoteValidation = useCallback(
    async (showToast = true) => {
      setConnectionStatus({ status: "unknown", color: GetConnectionColor("unknown") });
      const current = valueRef.current;
      // Nothing to check without a URL and token
      if (!current.api_token.trim() || !current.url.trim()) {
        return;
      }

      setTestingToken(true);
      const check = ++latestCheck.current;
      const start = Date.now();
      const { valid, message, media_server, status_code } = await ValidateMediaServerInfo(current, showToast);
      const elapsed = Date.now() - start;
      const minDelay = 400; // milliseconds

      if (elapsed < minDelay) {
        await new Promise((resolve) => setTimeout(resolve, minDelay - elapsed));
      }
      // A newer check has started
      if (check !== latestCheck.current) return;
      setTestingToken(false);

      if (valid) {
        setRemoteError(null);
        setConnectionStatus({ status: "ok", color: GetConnectionColor("ok") });
        if (media_server && media_server.user_id && media_server.user_id !== current.user_id) {
          onChange("user_id", media_server.user_id);
        }
      } else {
        const tokenRejected = status_code === 401 || status_code === 403;
        setRemoteError(
          tokenRejected
            ? { field: "api_token", message: `${current.type} rejected the token, check that it's right.` }
            : { field: "url", message: message || "Couldn't connect to the media server." }
        );
        setConnectionStatus({ status: "error", color: GetConnectionColor("error") });
      }
    },
    [onChange]
  );

  useEffect(() => {
    if (configAlreadyLoaded && !hasRunInitialValidation.current) {
      runRemoteValidation(false); // No toast on initial load
      hasRunInitialValidation.current = true;
    }
  }, [configAlreadyLoaded, runRemoteValidation]);

  const removeLibraryByIndex = (index: number) => {
    onChange(
      "libraries",
      libraries.filter((_, i) => i !== index)
    );
  };

  const replaceLibraries = (names: string[]) => {
    onChange(
      "libraries",
      names.map((n) => ({ title: n, id: "", type: "" }))
    );
  };

  const fetchServerLibraries = async () => {
    if (!editing || libraryFetchLoading) return;
    setLibraryFetchLoading(true);
    const resp = await GetLibrarySectionOptions(value);
    setLibraryFetchLoading(false);
    if (resp.status !== "success" || !Array.isArray(resp.data?.library_sections)) {
      return;
    }
    replaceLibraries(resp.data.library_sections.map((lib) => lib.title));
  };

  // Load all of the server's libraries once connected, once per server and only if none are added yet
  const autoLoadedLibrariesFor = useRef("");
  useEffect(() => {
    if (!autoLoadLibraries || connectionStatus.status !== "ok" || libraries.length > 0) return;
    const server = `${value.type}|${value.url}|${value.api_token}`;
    if (autoLoadedLibrariesFor.current === server) return;
    autoLoadedLibrariesFor.current = server;
    void fetchServerLibraries();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [autoLoadLibraries, connectionStatus.status, libraries.length, value.type, value.url, value.api_token]);

  // Plex OAuth Flow (Get PIN and ID)
  const handleGetPlexPinAndID = async () => {
    const resp = await GetPlexPinAndID();
    if (resp.status !== "success" || !resp.data?.plex_id || !resp.data?.plex_pin) {
      return;
    }
    const { plex_id, plex_pin } = resp.data;
    setPlexPIN(plex_pin);
    setPlexID(plex_id);
  };

  // Plex OAuth Flow (Open Plex OAuth Window)
  const handleOpenPlexOAuthWindow = () => {
    if (plexID === "" || plexPIN === "") return;
    const plexOAuthURL = `https://app.plex.tv/auth/#?clientID=${PLEX_CLIENT_ID}&code=${plexPIN}&context%5Bdevice%5D%5Bproduct%5D=${PLEX_PRODUCT}`;
    const width = 500;
    const height = 700;
    const left = window.screenX + (window.outerWidth - width) / 2;
    const top = window.screenY + (window.outerHeight - height) / 2.5;

    const oauthWindow = window.open(
      plexOAuthURL,
      "Plex OAuth",
      `width=${width},height=${height},left=${left},top=${top},resizable=yes,scrollbars=yes,status=yes`
    );
    if (oauthWindow) {
      setPlexOAuthWindow(oauthWindow);
    }
  };

  // Plex OAuth Flow (Poll for OAuth Completion)
  useEffect(() => {
    if (plexID === "" || plexPIN === "" || !plexOAuthWindow) return;

    const interval = setInterval(async () => {
      const resp = await CheckAuthStatusWithPlex(plexID);
      if (resp.status !== "success" || !resp.data) {
        return;
      }
      const { authenticated, auth_token, connections_available } = resp.data;
      if (authenticated) {
        // Set the token and available connections
        onChange("api_token", auth_token || "");
        setPlexConnectionsAvailable(connections_available || []);
        setSignInWithPlex(true);
        // Close the OAuth window
        if (plexOAuthWindow && !plexOAuthWindow.closed) {
          plexOAuthWindow.close();
        }
        setPlexOAuthWindow(null);
      }
    }, 3000);

    return () => clearInterval(interval);
  }, [plexID, plexPIN, plexOAuthWindow, onChange]);

  let displayValue = "Select server connection...";
  if (value.url) {
    try {
      const url = new URL(value.url);
      const showPort = url.port && url.port !== "443";
      displayValue = showPort ? `${url.hostname}:${url.port}` : url.hostname;
    } catch {
      displayValue = value.url;
    }
  }

  const exampleHost = value.type ? value.type.toLowerCase() : "server";
  const examplePort = DEFAULT_PORTS[value.type] ?? "8096";

  return (
    <PreferenceCard
      icon={Server}
      logo={SERVER_TYPE_ICONS[value.type]}
      title={title}
      description={description}
      invalid={Object.values(displayErrors).some(Boolean)}
      highlighted={highlighted}
      className={className}
      status={
        <>
          {badge && (
            <Badge variant="secondary" className="h-5 px-1.5 text-[11px]">
              {badge}
            </Badge>
          )}
          <ConnectionStatus status={connectionStatus.status} checking={testingToken} />
        </>
      }
      action={
        <>
          {headerActions}
          {!(editing && !showActions) && (
            <Button
              variant="outline"
              size="sm"
              disabled={testingToken}
              onClick={() => runRemoteValidation()}
              className="cursor-pointer"
            >
              {testingToken ? "Testing..." : "Test Connection"}
            </Button>
          )}
        </>
      }
    >
      {/* Type */}
      <PreferenceRow
        label="Type"
        htmlFor="media-server-type-trigger"
        dirty={dirtyFields.type}
        error={errors.type}
        stackOnPhones
      >
        <Select
          disabled={!editing}
          value={value.type}
          onValueChange={(v) => {
            value.url = "";
            value.api_token = "";
            value.user_id = "";
            value.libraries = [];
            setPlexID("");
            setPlexPIN("");
            setPlexConnectionsAvailable([]);
            setSignInWithPlex(false);
            onChange("type", v);
            if (v === "Plex") {
              handleGetPlexPinAndID();
            }
          }}
        >
          <SelectTrigger
            id="media-server-type-trigger"
            className={cn("w-full cursor-pointer sm:w-44", dirtyFields.type && "border-amber-500")}
          >
            <SelectValue placeholder="Select type..." />
          </SelectTrigger>
          <SelectContent>
            {SERVER_TYPES.map((t) => (
              <SelectItem className="cursor-pointer" key={t} value={t}>
                <span className="flex items-center gap-2">
                  <img src={SERVER_TYPE_ICONS[t]} alt="" aria-hidden="true" className="h-4 w-4 object-contain" />
                  {t}
                </span>
              </SelectItem>
            ))}
            <SelectScrollUpButton />
            <SelectScrollDownButton />
          </SelectContent>
        </Select>
      </PreferenceRow>

      {/* Name */}
      {showName && (
        <PreferenceRow
          label="Name"
          help="The name of the media server. It can be anything you want, and is only used for display."
          htmlFor={`media-server-name-${value.id ?? "new"}`}
          dirty={dirtyFields.name}
          stackOnPhones
        >
          <Input
            id={`media-server-name-${value.id ?? "new"}`}
            disabled={!editing}
            placeholder={value.type || "Media Server"}
            value={value.name ?? ""}
            onChange={(e) => onChange("name", e.target.value)}
            className={cn("w-full sm:w-64", dirtyFields.name && "border-amber-500")}
          />
        </PreferenceRow>
      )}

      {/* If the Type is Plex, then show a Sign in with Plex button here */}
      {editing && value.type === "Plex" && plexPIN && plexID && plexConnectionsAvailable.length === 0 && (
        <PreferenceBlock className="flex flex-col items-center gap-2 py-4">
          <Button
            type="button"
            disabled={!editing}
            onClick={handleOpenPlexOAuthWindow}
            className="cursor-pointer bg-[#e5a00d] font-semibold text-black hover:bg-[#e5a00d]/90"
          >
            <img src="/plex-logo.svg" alt="" aria-hidden="true" className="h-5 w-5" />
            Sign in with Plex
          </Button>
          {!signInWithPlex && (
            <span className="text-center text-xs text-muted-foreground">or enter the URL and token below</span>
          )}
        </PreferenceBlock>
      )}

      {/* URL */}
      {signInWithPlex && value.type === "Plex" && plexConnectionsAvailable.length > 0 ? (
        <PreferenceRow
          label="Server Connection"
          htmlFor="media-server-connection-trigger"
          dirty={dirtyFields.url}
          error={errors.url}
          stacked
        >
          <Select
            disabled={!editing}
            value={value.url}
            onValueChange={(v) => {
              onChange("url", v);
            }}
          >
            <SelectTrigger
              id="media-server-connection-trigger"
              className={cn("w-full cursor-pointer", dirtyFields.url && "border-amber-500")}
            >
              <SelectValue placeholder={displayValue} />
            </SelectTrigger>

            <SelectContent>
              <SelectScrollUpButton />
              {plexConnectionsAvailable.flatMap((server, serverIndex) =>
                (server.connections || []).map((c, connIndex) => {
                  const showPort = c.port && c.port !== 443;
                  const label = !showPort ? c.uri.replace(/:\d+$/, "") : c.uri;

                  return (
                    <SelectItem
                      className="cursor-pointer"
                      key={`${serverIndex}-${connIndex}-${label}`}
                      value={!showPort ? c.uri.replace(/:\d+$/, "") : c.uri}
                    >
                      <div className="flex items-center gap-2">
                        <span className="block text-xs ">{label}</span>{" "}
                        {c.local && (
                          <span className="ml-1 px-1.5 py-0.5 rounded bg-green-100 text-green-700 text-[10px] font-semibold">
                            Local
                          </span>
                        )}
                        {c.relay && (
                          <span className="ml-1 px-1.5 py-0.5 rounded bg-yellow-100 text-yellow-700 text-[10px] font-semibold">
                            Relay
                          </span>
                        )}
                      </div>
                    </SelectItem>
                  );
                })
              )}
              <SelectScrollDownButton />
            </SelectContent>
          </Select>
        </PreferenceRow>
      ) : (
        <PreferenceRow
          label="URL"
          help={
            <>
              Like https://{exampleHost}.example.com or http://192.168.1.10:{examplePort}. It needs http:// or https://,
              and an IP address needs a port.
              {value.type === "Silo" && " Use the main Silo server URL, not the Jellyfin compatibility URL."}
            </>
          }
          htmlFor={`media-server-url-${value.id ?? "new"}`}
          dirty={dirtyFields.url}
          error={errors.url}
          stacked
        >
          <Input
            id={`media-server-url-${value.id ?? "new"}`}
            disabled={!editing}
            placeholder="https://server.example.com"
            value={value.url}
            onChange={(e) => onChange("url", e.target.value)}
            onBlur={checkURLNow}
            className={cn("w-full", dirtyFields.url && "border-amber-500")}
          />
        </PreferenceRow>
      )}

      {/* External URL */}
      <PreferenceRow
        label="External URL"
        help={
          <>
            Optional. Where your browser opens {value.type || "the media server"}, when the URL above only works inside
            aura&apos;s network, like a Docker network. Links to items use it
            {value.type === "Plex" ? ", and without it they open on app.plex.tv" : ""}.
          </>
        }
        htmlFor={`media-server-external-url-${value.id ?? "new"}`}
        dirty={dirtyFields.external_url}
        error={errors.external_url}
        stacked
      >
        <Input
          id={`media-server-external-url-${value.id ?? "new"}`}
          disabled={!editing}
          placeholder="https://server.example.com"
          value={value.external_url ?? ""}
          onChange={(e) => onChange("external_url", e.target.value)}
          className={cn("w-full", dirtyFields.external_url && "border-amber-500")}
        />
      </PreferenceRow>

      {/* Token */}
      <PreferenceRow
        label="Token"
        help={
          value.type === "Silo"
            ? "An API key from an admin account. Setting its rate tier to elevated in Silo is recommended, as Silo limits how many requests an API key can make."
            : undefined
        }
        htmlFor={`media-server-token-${value.id ?? "new"}`}
        dirty={dirtyFields.api_token}
        error={errors.api_token}
        stacked
      >
        <Input
          id={`media-server-token-${value.id ?? "new"}`}
          disabled={!editing || (value.type === "Plex" && signInWithPlex)}
          type="text"
          placeholder="API token"
          value={value.api_token}
          onChange={(e) => onChange("api_token", e.target.value)}
          onBlur={() => runRemoteValidation()}
          className={cn("w-full", dirtyFields.api_token && "border-amber-500")}
        />
      </PreferenceRow>

      {/* User ID (Emby / Jellyfin) or Profile ID (Silo) */}
      {USER_ID_REQUIRED_TYPES.has(value.type) && (
        <PreferenceRow
          label={getUserIDLabel(value.type)}
          help={
            value.type === "Silo"
              ? "The primary profile of the API key's account. It's filled in once the URL and token work."
              : "It's filled in once the URL and token work."
          }
          dirty={dirtyFields.user_id}
          error={errors.user_id}
          stacked
        >
          <Input
            disabled={true}
            value={value.user_id ?? ""}
            placeholder={value.type === "Silo" ? "Silo profile id" : "Emby/Jellyfin user id"}
            className={cn("w-full font-mono text-xs sm:text-sm", dirtyFields.user_id && "border-amber-500")}
          />
        </PreferenceRow>
      )}

      {/* Libraries */}
      <PreferenceRow
        label="Libraries"
        description={editing ? "Click a library to remove it." : undefined}
        dirty={dirtyFields.libraries}
        error={errors.libraries}
        stacked
      >
        <div className="flex flex-wrap items-center gap-2">
          {libraries.length === 0 && (
            <span className="inline-flex h-7 items-center rounded-full border border-dashed px-3 text-xs text-muted-foreground">
              No libraries added
            </span>
          )}
          {libraries.map((lib, i) => (
            <button
              type="button"
              key={i}
              disabled={!editing}
              className={cn(
                "group inline-flex h-7 items-center gap-1 rounded-full px-3 text-xs ring-1 ring-inset transition-colors",
                editing
                  ? "cursor-pointer bg-secondary text-secondary-foreground ring-border hover:bg-red-500/15 hover:text-red-500 hover:ring-red-500/40"
                  : "bg-muted text-muted-foreground ring-transparent"
              )}
              onClick={() => removeLibraryByIndex(i)}
              title={editing ? `Remove ${lib.title}` : lib.title}
            >
              {lib.title}
              {editing && <X className="h-3 w-3 opacity-50 group-hover:opacity-100" />}
            </button>
          ))}
          {editing && (
            <Button
              type="button"
              onClick={fetchServerLibraries}
              variant="outline"
              size="sm"
              className="h-7 cursor-pointer rounded-full px-3 text-xs"
              title="Load every library from the media server"
              disabled={libraryFetchLoading}
            >
              <RefreshCcw className={cn("h-3.5 w-3.5", libraryFetchLoading && "animate-spin")} />
              Reload
            </Button>
          )}
        </div>
      </PreferenceRow>

      {/* Enable Sort by Episode Added Date */}
      {/* Only the main media server's items are shown on the Media Items page */}
      {value.type === "Plex" && isMainServer && (
        <PreferenceSwitch
          label='Enable "Sort by Episode Added Date"'
          description="Adds the New Episode Added sort on the Media Items page."
          help="Adds the New Episode Added sort on the Media Items page. It needs an extra request to Plex for every show, so turning it off makes large libraries load faster."
          checked={!!value.enable_sort_by_episode_added_date}
          onCheckedChange={(c) => onChange("enable_sort_by_episode_added_date", c)}
          disabled={!editing}
          dirty={dirtyFields.enable_sort_by_episode_added_date}
        />
      )}

      {/* Plex Websocket Listener */}
      {/* Only the main media server listens for Plex events */}
      {value.type === "Plex" && isMainServer && (
        <PreferenceSwitch
          label="Enable Plex Websocket Listener"
          description="Apply saved images again when Plex refreshes an item."
          help="Listen for Plex library refreshes, and apply the saved images again to refreshed items. It keeps a connection open to Plex."
          checked={!!value.enable_plex_event_listener}
          onCheckedChange={(c) => onChange("enable_plex_event_listener", c)}
          disabled={!editing}
          dirty={dirtyFields.enable_plex_event_listener}
        />
      )}

      {children}
    </PreferenceCard>
  );
};
