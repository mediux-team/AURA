"use client";

import { ValidateURL } from "@/helper/validation/validate-url";
import { SendTestNotification } from "@/services/validation/notification";
import {
  Bell,
  type LucideIcon,
  MessageSquareText,
  MessagesSquare,
  Plus,
  RotateCcw,
  Send,
  Smartphone,
  Trash2,
  Webhook,
} from "lucide-react";

import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { GetConnectionColor } from "@/components/settings-onboarding/ConfigSectionMediaServer";
import type { ConfigConnectionStatus } from "@/components/settings-onboarding/ConfigSectionSonarrRadarr";
import {
  ConnectionStatus,
  PreferenceAddBar,
  PreferenceCard,
  PreferenceRow,
  PreferenceSwitch,
} from "@/components/settings-onboarding/preference-card";
import { VariablePicker, insertAtCursor } from "@/components/shared/variable-picker";
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from "@/components/ui/accordion";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";

import { cn } from "@/lib/cn";
import { log } from "@/lib/logger";

import type {
  AppConfig,
  AppConfigNotificationDiscord,
  AppConfigNotificationGotify,
  AppConfigNotificationProviders,
  AppConfigNotificationPushover,
  AppConfigNotificationTemplate,
  AppConfigNotificationWebhook,
  AppConfigNotifications,
  NotificationTemplateVariablesCatalog,
} from "@/types/config/config";

interface ConfigSectionNotificationsProps {
  value: AppConfigNotifications;
  editing: boolean;
  dirtyFields?: {
    enabled?: boolean;
    providers?: Array<
      Partial<
        Record<
          string,
          | boolean
          | {
              enabled?: boolean;
              webhook?: boolean;
              user_key?: boolean;
              api_token?: boolean;
              url?: boolean;
              headers?: Record<string, boolean>;
            }
        >
      >
    >;
    templates?: Partial<Record<keyof AppConfigNotificationTemplate, boolean>>;
    footer?: boolean;
  };
  onChange: <K extends keyof AppConfigNotifications>(field: K, value: AppConfigNotifications[K]) => void;
  errorsUpdate?: (errors: Record<string, string>) => void;
  configAlreadyLoaded: boolean;
  templateVariablesCatalog?: NotificationTemplateVariablesCatalog | null;
  showSiloPlugin?: boolean;
}

const PROVIDER_TYPES = ["Discord", "Pushover", "Gotify", "Webhook"] as const;

const PROVIDER_ICONS: Record<string, LucideIcon> = {
  Discord: MessagesSquare,
  Pushover: Smartphone,
  Gotify: Bell,
  Webhook: Webhook,
};

const TEMPLATE_TITLES: Partial<Record<keyof AppConfigNotificationTemplate, string>> = {
  app_startup: "App Startup",
  test_notification: "Test Notification",
  autodownload: "Auto Download",
  download_queue: "Download Queue",
  new_item_auto_download: "Auto Download from Favorite Creators",
  new_sets_available_for_ignored_items: "New Sets Available for Ignored Item",
  new_sets_available_for_saved_items: "New Sets Available for Saved Item",
  check_for_media_item_changes_job: "Check For Media Item Changes Job",
  sonarr_notification: "Sonarr Notification",
  silo_plugin: "Silo Plugin",
};

const TEMPLATE_SUPPORTS_IMAGE: Partial<Record<keyof AppConfigNotificationTemplate, boolean>> = {
  app_startup: false,
  test_notification: false,
  autodownload: true,
  download_queue: true,
  new_item_auto_download: true,
  new_sets_available_for_ignored_items: true,
  new_sets_available_for_saved_items: true,
  check_for_media_item_changes_job: false,
  sonarr_notification: true,
  silo_plugin: true,
};

// hasSiloMediaServer is whether a Silo server is in use, the Silo Plugin template is only for Silo
export const hasSiloMediaServer = (config: AppConfig) =>
  config.media_server?.type === "Silo" ||
  (config.media_servers ?? []).some((server) => server.type === "Silo" && server.enabled !== false);

const TEMPLATE_VAR_REGEX = /\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}/g;

export const ConfigSectionNotifications: React.FC<ConfigSectionNotificationsProps> = ({
  value,
  editing,
  dirtyFields = {},
  onChange,
  errorsUpdate,
  configAlreadyLoaded,
  templateVariablesCatalog,
  showSiloPlugin = false,
}) => {
  const prevErrorsRef = useRef<string>("");
  const hasRunInitialValidation = useRef(false);

  // The title and message fields of each template, to add variables at the cursor
  const templateFieldRefs = useRef<
    Partial<
      Record<
        keyof AppConfigNotificationTemplate,
        { title?: HTMLInputElement | null; message?: HTMLTextAreaElement | null }
      >
    >
  >({});

  // Local select state for adding providers
  const [newProviderType, setNewProviderType] = useState<string>("Discord");

  // State to track editing header keys
  const [editingHeaderKeys, setEditingHeaderKeys] = useState<Record<number, Record<string, string>>>({});

  const providers = useMemo(() => (Array.isArray(value.providers) ? value.providers : []), [value.providers]);

  const templates = useMemo(() => value.templates || {}, [value.templates]);

  // State to track app connection testing
  const [appConnectionStatus, setAppConnectionStatus] = useState<Record<number, ConfigConnectionStatus>>({});
  const [remoteTokenErrors, setRemoteTokenErrors] = useState<Record<number, string | null>>({});
  const [testingProviders, setTestingProviders] = useState<Record<number, boolean>>({});

  const templateKeys = useMemo(
    () =>
      (Object.keys(TEMPLATE_TITLES) as Array<keyof AppConfigNotificationTemplate>).filter(
        (key) => key !== "silo_plugin" || showSiloPlugin
      ),
    [showSiloPlugin]
  );
  const templateVariables = useMemo(() => templateVariablesCatalog, [templateVariablesCatalog]);

  // The footer, shared by every notification
  const footerRef = useRef<HTMLInputElement | null>(null);
  const footerVars = templateVariables?.template_variables?.footer || [];
  const defaultFooter = templateVariables?.default_footer;

  const getUsedVars = (text: string) => {
    const set = new Set<string>();
    for (const m of text.matchAll(TEMPLATE_VAR_REGEX)) {
      if (m[0]) set.add(m[0]);
    }
    return [...set];
  };
  const unknownFooterVars = templateVariables
    ? getUsedVars(value.footer ?? "").filter((v) => !footerVars.includes(v))
    : [];

  // ----- Validation -----
  const errors = useMemo(() => {
    const errs: Record<string, string> = {};

    if (value.enabled) {
      // At least one enabled provider recommended
      if (!providers.some((p) => p.enabled)) {
        errs["Providers"] = "Enable at least one provider or disable notifications.";
      }
    }

    providers.forEach((p, idx) => {
      if (value.enabled && p.enabled) {
        if (p.provider === "Discord") {
          const discord = p.discord;
          const webhook = (discord?.webhook || "").trim();
          if (!webhook) {
            errs[`Providers.[${idx}].Discord.Webhook`] = "Webhook URL required.";
          } else if (!/^https?:\/\//i.test(webhook)) {
            errs[`Providers.[${idx}].Discord.Webhook`] = "Webhook must start with http(s)://";
          }
          if (remoteTokenErrors[idx]) {
            errs[`Providers.[${idx}].Discord.Webhook`] = remoteTokenErrors[idx] || "Connection failed.";
          }
        } else if (p.provider === "Pushover") {
          const push = p.pushover;
          if (!(push?.user_key || "").trim()) {
            errs[`Providers.[${idx}].Pushover.UserKey`] = "User key required.";
          }
          if (!(push?.api_token || "").trim()) {
            errs[`Providers.[${idx}].Pushover.ApiToken`] = "App token required.";
          }
          if (remoteTokenErrors[idx]) {
            errs[`Providers.[${idx}].Pushover.ApiToken`] = remoteTokenErrors[idx] || "Connection failed.";
          }
        } else if (p.provider === "Gotify") {
          const gotify = p.gotify;
          const rawURL = (gotify?.url || "").trim();
          if (!rawURL) {
            errs[`Providers.[${idx}].Gotify.URL`] = "URL required.";
          } else {
            const urlErr = ValidateURL(rawURL);
            if (urlErr) errs[`Providers.[${idx}].Gotify.URL`] = urlErr;
          }
          if (!(gotify?.api_token || "").trim()) {
            errs[`Providers.[${idx}].Gotify.ApiToken`] = "App token required.";
          }
          if (remoteTokenErrors[idx]) {
            errs[`Providers.[${idx}].Gotify.ApiToken`] = remoteTokenErrors[idx] || "Connection failed.";
          }
        } else if (p.provider === "Webhook") {
          const webhook = p.webhook;
          const rawURL = (webhook?.url || "").trim();
          if (!rawURL) {
            errs[`Providers.[${idx}].Webhook.URL`] = "URL required.";
          } else {
            const urlErr = ValidateURL(rawURL);
            if (urlErr) errs[`Providers.[${idx}].Webhook.URL`] = urlErr;
          }
        }
      }
    });

    return errs;
  }, [value.enabled, providers, remoteTokenErrors]);

  // Emit errors
  useEffect(() => {
    if (!errorsUpdate) return;
    const serialized = JSON.stringify(errors);
    if (serialized === prevErrorsRef.current) return;
    prevErrorsRef.current = serialized;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  // ----- Mutators -----
  const setProviders = (next: AppConfigNotificationProviders[]) => onChange("providers", next);

  const addProvider = () => {
    if (!editing) return;
    const type = newProviderType;
    let newEntry: AppConfigNotificationProviders;
    if (type === "Discord") {
      newEntry = {
        provider: "Discord",
        enabled: true,
        discord: { webhook: "" },
      };
    } else if (type === "Pushover") {
      newEntry = {
        provider: "Pushover",
        enabled: true,
        pushover: { user_key: "", api_token: "" },
      };
    } else if (type === "Gotify") {
      newEntry = {
        provider: "Gotify",
        enabled: true,
        gotify: { url: "", api_token: "" },
      };
    } else if (type === "Webhook") {
      newEntry = {
        provider: "Webhook",
        enabled: true,
        webhook: { url: "", headers: {} },
      };
    } else {
      return;
    }
    setProviders([...providers, newEntry]);
  };

  const removeProvider = (idx: number) => {
    if (!editing) return;
    const next = providers.slice();
    next.splice(idx, 1);
    setProviders(next);
  };

  const updateProvider = <K extends keyof AppConfigNotificationProviders>(
    idx: number,
    field: K,
    val: AppConfigNotificationProviders[K]
  ) => {
    const next = providers.slice();
    next[idx] = { ...next[idx], [field]: val };
    setProviders(next);
  };

  const updateDiscord = <K extends keyof AppConfigNotificationDiscord>(
    idx: number,
    field: K,
    val: AppConfigNotificationDiscord[K]
  ) => {
    const prov = providers[idx];
    if (!prov.discord) return;
    const next = providers.slice();
    next[idx] = {
      ...prov,
      discord: { ...prov.discord, [field]: val },
    };
    setProviders(next);
  };

  const updatePushover = <K extends keyof AppConfigNotificationPushover>(
    idx: number,
    field: K,
    val: AppConfigNotificationPushover[K]
  ) => {
    const prov = providers[idx];
    if (!prov.pushover) return;
    const next = providers.slice();
    next[idx] = {
      ...prov,
      pushover: { ...prov.pushover, [field]: val },
    };
    setProviders(next);
  };

  const updateGotify = <K extends keyof AppConfigNotificationGotify>(
    idx: number,
    field: K,
    val: AppConfigNotificationGotify[K]
  ) => {
    const prov = providers[idx];
    if (!prov.gotify) return;
    const next = providers.slice();
    next[idx] = {
      ...prov,
      gotify: { ...prov.gotify, [field]: val },
    };
    setProviders(next);
  };

  const updateWebhook = <K extends keyof AppConfigNotificationWebhook>(
    idx: number,
    field: K,
    val: AppConfigNotificationWebhook[K]
  ) => {
    const prov = providers[idx];
    if (!prov.webhook) return;
    const next = providers.slice();
    next[idx] = {
      ...prov,
      webhook: { ...prov.webhook, [field]: val },
    };
    setProviders(next);
  };

  const updateTemplate = (
    key: keyof AppConfigNotificationTemplate,
    patch: Partial<AppConfigNotificationTemplate[keyof AppConfigNotificationTemplate]>
  ) => {
    const current = templates[key] || {
      enabled: false,
      title: "",
      message: "",
      include_image: false,
    };

    onChange("templates", {
      ...templates,
      [key]: {
        ...current,
        ...patch,
      },
    });
  };

  // insertTemplateVariable puts the variable at the cursor of the title or message, or at the end
  const insertTemplateVariable = (
    key: keyof AppConfigNotificationTemplate,
    variable: string,
    target: "title" | "message"
  ) => {
    const tpl = templates[key] || {
      enabled: false,
      title: "",
      message: "",
      include_image: false,
    };
    const nextText = insertAtCursor(templateFieldRefs.current[key]?.[target], tpl[target] || "", variable);
    updateTemplate(key, { [target]: nextText } as Partial<
      AppConfigNotificationTemplate[keyof AppConfigNotificationTemplate]
    >);
  };

  const runRemoteValidation = useCallback(
    async (idx: number, showToast = true) => {
      const provider = providers[idx];
      if (!provider || !provider.enabled) return;

      // Set to unknown while testing
      setAppConnectionStatus((s) => ({
        ...s,
        [idx]: { status: "unknown", color: GetConnectionColor("unknown") },
      }));
      setTestingProviders((s) => ({ ...s, [idx]: true }));

      try {
        const start = Date.now();
        const { ok, message } = await SendTestNotification(
          provider,
          "test_notification",
          value.templates?.test_notification || {
            enabled: false,
            title: "aura • Test Notification",
            message: "Notifications from aura are working. Downloads, updates and alerts will show up here.",
            include_image: false,
          },
          showToast,
          value.footer
        );
        const elapsed = Date.now() - start;
        const minDelay = 400;

        if (elapsed < minDelay) {
          await new Promise((resolve) => setTimeout(resolve, minDelay - elapsed));
        }

        if (ok) {
          setRemoteTokenErrors((s) => ({ ...s, [idx]: null }));
          setAppConnectionStatus((s) => ({ ...s, [idx]: { status: "ok", color: GetConnectionColor("ok") } }));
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
      setTestingProviders((s) => ({ ...s, [idx]: false }));
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [providers]
  );

  useEffect(() => {
    if (configAlreadyLoaded && !hasRunInitialValidation.current) {
      // Run remote validation for all apps that have URL and API Token set
      providers.forEach((p, idx) => {
        if (p.enabled) {
          if (p.provider === "Discord" && p.discord?.webhook) {
            setTimeout(() => runRemoteValidation(idx, false), 200 * idx);
          } else if (p.provider === "Pushover" && p.pushover?.user_key && p.pushover?.api_token) {
            setTimeout(() => runRemoteValidation(idx, false), 200 * idx);
          } else if (p.provider === "Gotify" && p.gotify?.url && p.gotify?.api_token) {
            setTimeout(() => runRemoteValidation(idx, false), 200 * idx);
          } else if (p.provider === "Webhook" && p.webhook?.url) {
            setTimeout(() => runRemoteValidation(idx, false), 200 * idx);
          }
        }
      });
      hasRunInitialValidation.current = true;
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [configAlreadyLoaded, runRemoteValidation]);

  const enabledProviders = providers.filter((p) => p.enabled);
  const fieldsMissing = (p: AppConfigNotificationProviders) =>
    (p.provider === "Discord" && !p.discord?.webhook) ||
    (p.provider === "Pushover" && (!p.pushover?.user_key || !p.pushover?.api_token)) ||
    (p.provider === "Gotify" && (!p.gotify?.url || !p.gotify?.api_token)) ||
    (p.provider === "Webhook" && !p.webhook?.url);

  return (
    <div className="space-y-4">
      <PreferenceCard icon={Bell} title="Notifications" invalid={!!errors["Providers"]}>
        <PreferenceSwitch
          label="Enabled"
          help="Globally enable notifications."
          checked={value.enabled}
          onCheckedChange={(v) => onChange("enabled", v)}
          disabled={!editing}
          dirty={dirtyFields.enabled}
          error={errors["Providers"]}
        />
      </PreferenceCard>

      {providers.map((p, idx) => {
        const providerDirty = dirtyFields.providers?.[idx];
        const discordDirty =
          typeof providerDirty?.discord === "object" && providerDirty?.discord !== null ? providerDirty.discord : {};
        const pushoverDirty =
          typeof providerDirty?.pushover === "object" && providerDirty?.pushover !== null ? providerDirty.pushover : {};
        const gotifyDirty =
          typeof providerDirty?.gotify === "object" && providerDirty?.gotify !== null ? providerDirty.gotify : {};
        const webhookDirty =
          typeof providerDirty?.webhook === "object" && providerDirty?.webhook !== null ? providerDirty.webhook : {};
        const providerErrorEntries = Object.entries(errors).filter(([k]) => k.startsWith(`Providers.[${idx}]`));
        const fieldError = (suffix: string) => providerErrorEntries.find(([k]) => k.endsWith(suffix))?.[1];
        const connStatus = appConnectionStatus[idx] || { status: "unknown", color: "gray-500" };
        return (
          <PreferenceCard
            key={idx}
            icon={PROVIDER_ICONS[p.provider] ?? Bell}
            title={p.provider === "Webhook" ? "Custom Webhook" : p.provider}
            status={
              p.enabled && (
                <ConnectionStatus
                  status={connStatus.status}
                  checking={!!testingProviders[idx]}
                  labels={{ ok: "Test sent", error: "Test failed", unknown: "Not tested", checking: "Sending..." }}
                />
              )
            }
            invalid={providerErrorEntries.length > 0}
            highlighted={!!providerDirty && Object.values(providerDirty).some(Boolean)}
            action={
              <>
                <label
                  htmlFor={`notification-provider-enabled-${idx}`}
                  className="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground"
                >
                  Enabled
                  <Switch
                    id={`notification-provider-enabled-${idx}`}
                    disabled={!editing}
                    checked={p.enabled}
                    onCheckedChange={(v) => updateProvider(idx, "enabled", v)}
                    className="cursor-pointer"
                  />
                </label>
                {!(fieldsMissing(p) && !editing) && (
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={!value.enabled || !p.enabled || fieldsMissing(p) || !!testingProviders[idx]}
                    title={!value.enabled ? "Turn on notifications first" : undefined}
                    onClick={() => {
                      runRemoteValidation(idx);
                    }}
                    className="cursor-pointer"
                  >
                    <Send className="h-3.5 w-3.5" />
                    Test
                  </Button>
                )}
                {editing && (
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => removeProvider(idx)}
                    aria-label={`Remove ${p.provider}`}
                    title={`Remove ${p.provider}`}
                    className="h-8 w-8 cursor-pointer text-muted-foreground hover:bg-red-500/10 hover:text-red-500"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                )}
              </>
            }
          >
            {/* Discord Fields */}
            {p.provider === "Discord" && p.enabled && (
              <PreferenceRow
                label="Webhook URL"
                help="In Discord, open Server Settings, Integrations, Webhooks, then create a webhook for a channel and copy its URL."
                htmlFor={`discord-webhook-${idx}`}
                dirty={!!discordDirty?.webhook}
                error={fieldError("Discord.Webhook")}
                stacked
              >
                <Input
                  id={`discord-webhook-${idx}`}
                  disabled={!editing}
                  placeholder="https://discord.com/api/webhooks/..."
                  value={p.discord?.webhook || ""}
                  onChange={(e) => updateDiscord(idx, "webhook", e.target.value)}
                  className={cn(discordDirty?.webhook && "border-amber-500")}
                />
              </PreferenceRow>
            )}

            {/* Pushover Fields */}
            {p.provider === "Pushover" && p.enabled && (
              <div className="grid max-sm:divide-y max-sm:divide-border/50 sm:grid-cols-2 sm:divide-x sm:divide-border/50">
                <PreferenceRow
                  label="User Key"
                  help="On your Pushover dashboard."
                  htmlFor={`pushover-user-key-${idx}`}
                  dirty={!!pushoverDirty?.user_key}
                  error={fieldError("Pushover.UserKey")}
                  stacked
                >
                  <Input
                    id={`pushover-user-key-${idx}`}
                    disabled={!editing}
                    placeholder="User key"
                    value={p.pushover?.user_key || ""}
                    onChange={(e) => updatePushover(idx, "user_key", e.target.value)}
                    className={cn(pushoverDirty?.user_key && "border-amber-500")}
                  />
                </PreferenceRow>
                <PreferenceRow
                  label="App Token"
                  help="Under Your Applications in Pushover."
                  htmlFor={`pushover-app-token-${idx}`}
                  dirty={!!pushoverDirty?.api_token}
                  error={fieldError("Pushover.ApiToken")}
                  stacked
                >
                  <Input
                    id={`pushover-app-token-${idx}`}
                    disabled={!editing}
                    placeholder="App token"
                    value={p.pushover?.api_token || ""}
                    onChange={(e) => updatePushover(idx, "api_token", e.target.value)}
                    className={cn(pushoverDirty?.api_token && "border-amber-500")}
                  />
                </PreferenceRow>
              </div>
            )}

            {/* Gotify Fields */}
            {p.provider === "Gotify" && p.enabled && (
              <div className="grid max-sm:divide-y max-sm:divide-border/50 sm:grid-cols-2 sm:divide-x sm:divide-border/50">
                <PreferenceRow
                  label="URL"
                  help="Like https://gotify.example.com or http://192.168.1.10:8070."
                  htmlFor={`gotify-url-${idx}`}
                  dirty={!!gotifyDirty?.url}
                  error={fieldError("Gotify.URL")}
                  stacked
                >
                  <Input
                    id={`gotify-url-${idx}`}
                    disabled={!editing}
                    placeholder="https://gotify.example.com"
                    value={p.gotify?.url || ""}
                    onChange={(e) => updateGotify(idx, "url", e.target.value)}
                    className={cn(gotifyDirty?.url && "border-amber-500")}
                  />
                </PreferenceRow>
                <PreferenceRow
                  label="App Token"
                  help="Under Apps in Gotify."
                  htmlFor={`gotify-app-token-${idx}`}
                  dirty={!!gotifyDirty?.api_token}
                  error={fieldError("Gotify.ApiToken")}
                  stacked
                >
                  <Input
                    id={`gotify-app-token-${idx}`}
                    disabled={!editing}
                    placeholder="App token"
                    value={p.gotify?.api_token || ""}
                    onChange={(e) => updateGotify(idx, "api_token", e.target.value)}
                    className={cn(gotifyDirty?.api_token && "border-amber-500")}
                  />
                </PreferenceRow>
              </div>
            )}

            {/* Webhook Fields */}
            {p.provider === "Webhook" && p.enabled && (
              <PreferenceRow
                label="URL"
                help="aura sends a POST request to this URL for each notification."
                htmlFor={`webhook-url-${idx}`}
                dirty={!!webhookDirty?.url}
                error={fieldError("Webhook.URL")}
                stacked
              >
                <Input
                  id={`webhook-url-${idx}`}
                  disabled={!editing}
                  placeholder="https://example.com/webhook"
                  value={p.webhook?.url || ""}
                  onChange={(e) => updateWebhook(idx, "url", e.target.value)}
                  className={cn(webhookDirty?.url && "border-amber-500")}
                />
              </PreferenceRow>
            )}

            {p.provider === "Webhook" && p.enabled && (
              <PreferenceRow
                label="Custom Headers"
                help="Headers sent with each request, like an Authorization header."
                dirty={!!webhookDirty?.headers && Object.values(webhookDirty.headers).some(Boolean)}
                stacked
              >
                <div className="space-y-2">
                  {Object.entries(p.webhook?.headers || {}).map(([key, value], i) => (
                    <div key={key + i} className="flex items-center gap-2">
                      <Input
                        disabled={!editing}
                        placeholder="Header Name"
                        value={editingHeaderKeys[idx]?.[key] !== undefined ? editingHeaderKeys[idx][key] : key}
                        onChange={(e) => {
                          const val = e.target.value;
                          setEditingHeaderKeys((prev) => ({
                            ...prev,
                            [idx]: {
                              ...(prev[idx] || {}),
                              [key]: val,
                            },
                          }));
                        }}
                        onBlur={(e) => {
                          const rawKey = e.target.value.trim();
                          const newKey = rawKey.replace(/\s+/g, "_");
                          if (newKey && newKey !== key) {
                            const headers = { ...(p.webhook?.headers || {}) };
                            headers[newKey] = headers[key];
                            delete headers[key];
                            updateWebhook(idx, "headers", headers);
                          }
                          // Clean up local state for this key
                          setEditingHeaderKeys((prev) => {
                            const next = { ...(prev[idx] || {}) };
                            delete next[key];
                            return { ...prev, [idx]: next };
                          });
                        }}
                        className={cn(
                          "w-1/2 font-mono text-xs sm:text-sm",
                          webhookDirty?.headers?.[key] && "border-amber-500"
                        )}
                      />
                      <Input
                        disabled={!editing}
                        placeholder="Header Value"
                        value={value}
                        onChange={(e) => {
                          const headers = { ...(p.webhook?.headers || {}) };
                          headers[key] = e.target.value;
                          updateWebhook(idx, "headers", headers);
                        }}
                        className={cn(
                          "w-1/2 font-mono text-xs sm:text-sm",
                          webhookDirty?.headers?.[key] && "border-amber-500"
                        )}
                      />
                      {editing && (
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => {
                            const headers = { ...(p.webhook?.headers || {}) };
                            delete headers[key];
                            updateWebhook(idx, "headers", headers);
                          }}
                          aria-label="Remove header"
                          className="h-8 w-8 shrink-0 cursor-pointer text-muted-foreground hover:bg-red-500/10 hover:text-red-500"
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      )}
                    </div>
                  ))}
                  {editing && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="cursor-pointer"
                      onClick={() => {
                        const headers = { ...(p.webhook?.headers || {}) };
                        let i = 1;
                        const newKey = "Header";
                        while (headers[newKey + i]) i++;
                        headers[newKey + i] = "";
                        updateWebhook(idx, "headers", headers);
                      }}
                    >
                      <Plus className="h-4 w-4" />
                      Add Header
                    </Button>
                  )}
                </div>
              </PreferenceRow>
            )}
          </PreferenceCard>
        );
      })}

      {editing && (
        <PreferenceAddBar label={providers.length === 0 ? "No notification providers yet" : "Add another"}>
          <Select value={newProviderType} onValueChange={(v) => setNewProviderType(v)}>
            <SelectTrigger className="h-8 w-32 cursor-pointer" aria-label="Provider to add">
              <SelectValue placeholder="Type" />
            </SelectTrigger>
            <SelectContent>
              {PROVIDER_TYPES.map((p) => (
                <SelectItem key={p} value={p} className="cursor-pointer">
                  {p}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button type="button" variant="outline" size="sm" onClick={addProvider} className="cursor-pointer">
            <Plus className="h-4 w-4" />
            Add
          </Button>
        </PreferenceAddBar>
      )}

      {/* Notification Templates */}
      <PreferenceCard
        icon={MessageSquareText}
        title="Custom Notification Templates"
        help={
          <>
            The title and message of each notification. Use variables like{" "}
            <span className="font-mono">{"{{AppName}}"}</span>.
          </>
        }
      >
        {/* The footer is shared by every notification */}
        <div className="space-y-1 border-b border-border/50 px-4 py-3.5 sm:px-5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <label htmlFor="notification-footer" className="flex items-center gap-2 text-sm font-medium">
              Footer
              {dirtyFields.footer && (
                <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-amber-500" title="Not saved yet" />
              )}
            </label>
            {editing && defaultFooter !== undefined && (value.footer ?? "") !== defaultFooter && (
              <Button
                variant="outline"
                size="sm"
                className="cursor-pointer"
                onClick={() => onChange("footer", defaultFooter)}
              >
                <RotateCcw className="h-3.5 w-3.5" />
                Restore Default
              </Button>
            )}
          </div>
          <p className="text-xs text-muted-foreground">
            The line at the bottom of every notification. Remove any part you don&apos;t want, or all of it for no
            footer.
          </p>
          <div className="flex items-center gap-2">
            <VariablePicker
              variables={footerVars}
              disabled={!editing}
              label="the footer"
              onPick={(variable) => onChange("footer", insertAtCursor(footerRef.current, value.footer ?? "", variable))}
            />
            <Input
              id="notification-footer"
              ref={footerRef}
              disabled={!editing}
              value={value.footer ?? ""}
              onChange={(e) => onChange("footer", e.target.value)}
              placeholder="No footer"
              className="h-8 text-xs sm:h-9 sm:text-sm"
            />
          </div>
          {unknownFooterVars.length > 0 && (
            <p className="text-xs text-red-500">Unknown variable(s): {unknownFooterVars.join(", ")}</p>
          )}
        </div>

        <Accordion type="multiple" className="divide-y divide-border/50">
          {templateKeys.map((key) => {
            const tpl = templates[key] || {
              enabled: false,
              title: "",
              message: "",
              include_image: false,
            };

            const allowedVars = templateVariables?.template_variables?.[String(key)] || [];
            const usedVars = [...getUsedVars(tpl.title || ""), ...getUsedVars(tpl.message || "")];
            const unknownVars = templateVariables ? [...new Set(usedVars.filter((v) => !allowedVars.includes(v)))] : [];
            const supportsImage = TEMPLATE_SUPPORTS_IMAGE[key] ?? true;
            const defaultTpl = templateVariables?.default_templates?.[key];
            const isDefault =
              !defaultTpl ||
              ((tpl.title || "") === defaultTpl.title &&
                (tpl.message || "") === defaultTpl.message &&
                (!supportsImage || !!tpl.include_image === !!defaultTpl.include_image));
            const templateDirty = dirtyFields.templates?.[key];
            const label = TEMPLATE_TITLES[key] || key;

            return (
              <AccordionItem key={String(key)} value={String(key)} className="border-b-0 px-4 sm:px-5">
                <AccordionTrigger className="min-w-0 cursor-pointer py-3.5 hover:no-underline">
                  <span className="min-w-0 flex-1 text-left">
                    <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      <span className="text-sm font-medium">{label}</span>
                      {templateDirty && (
                        <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-amber-500" title="Not saved yet" />
                      )}
                      <span
                        className={cn(
                          "shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-medium ring-1 ring-inset",
                          tpl.enabled
                            ? "bg-green-500/10 text-green-600 ring-green-500/30 dark:text-green-400"
                            : "text-muted-foreground ring-border"
                        )}
                      >
                        {tpl.enabled ? "On" : "Off"}
                      </span>
                    </span>
                    {!isDefault && (
                      <span className="mt-0.5 block text-xs font-normal text-muted-foreground">Customized</span>
                    )}
                  </span>
                </AccordionTrigger>

                <AccordionContent className="space-y-4 pb-4">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <label
                      htmlFor={`template-enabled-${String(key)}`}
                      className="flex cursor-pointer items-center gap-2 text-sm font-medium"
                    >
                      <Switch
                        id={`template-enabled-${String(key)}`}
                        disabled={!editing}
                        checked={!!tpl.enabled}
                        onCheckedChange={(v) => updateTemplate(key, { enabled: v })}
                        className="cursor-pointer"
                      />
                      Send this notification
                    </label>

                    <div className="flex items-center gap-2">
                      {/* Restore Default Button */}
                      {editing && !isDefault && defaultTpl && (
                        <Button
                          variant="outline"
                          size="sm"
                          className="cursor-pointer"
                          onClick={() =>
                            updateTemplate(key, {
                              title: defaultTpl.title,
                              message: defaultTpl.message,
                              include_image: defaultTpl.include_image,
                            })
                          }
                        >
                          <RotateCcw className="h-3.5 w-3.5" />
                          Restore Default
                        </Button>
                      )}

                      {/* Test Button */}
                      {value.enabled && tpl.enabled && enabledProviders.length > 0 && unknownVars.length === 0 && (
                        <Button
                          variant="outline"
                          size="sm"
                          className="cursor-pointer"
                          onClick={() => {
                            log("INFO", "Settings", "Notifications", "Testing notification with template", {
                              ...tpl,
                              title: tpl.title || "Test Title",
                              message: tpl.message || "Test Message",
                            });
                            for (const p of enabledProviders) {
                              SendTestNotification(p, key, tpl, true, value.footer);
                            }
                          }}
                        >
                          <Send className="h-3.5 w-3.5" />
                          Test
                        </Button>
                      )}
                    </div>
                  </div>

                  <div className="space-y-1">
                    <label className="text-xs font-medium text-muted-foreground">Title</label>
                    <div className="flex items-center gap-2">
                      <VariablePicker
                        variables={allowedVars}
                        disabled={!editing || !tpl.enabled}
                        label={`the ${label} title`}
                        onPick={(variable) => insertTemplateVariable(key, variable, "title")}
                      />
                      <Input
                        ref={(el) => {
                          templateFieldRefs.current[key] = { ...templateFieldRefs.current[key], title: el };
                        }}
                        disabled={!editing || !tpl.enabled}
                        value={tpl.title || ""}
                        onChange={(e) => updateTemplate(key, { title: e.target.value })}
                        placeholder="Notification title"
                        className="h-8 text-xs sm:h-9 sm:text-sm"
                      />
                    </div>
                  </div>

                  <div className="space-y-1">
                    <label className="text-xs font-medium text-muted-foreground">Message</label>
                    <div className="flex items-start gap-2">
                      <VariablePicker
                        variables={allowedVars}
                        disabled={!editing || !tpl.enabled}
                        label={`the ${label} message`}
                        onPick={(variable) => insertTemplateVariable(key, variable, "message")}
                      />
                      <Textarea
                        ref={(el) => {
                          templateFieldRefs.current[key] = { ...templateFieldRefs.current[key], message: el };
                        }}
                        disabled={!editing || !tpl.enabled}
                        value={tpl.message || ""}
                        onChange={(e) => updateTemplate(key, { message: e.target.value })}
                        placeholder="Notification message"
                        className="min-h-[80px] w-full resize-y text-xs sm:text-sm"
                      />
                    </div>
                  </div>

                  {supportsImage && (
                    <label
                      htmlFor={`template-image-${String(key)}`}
                      className="flex cursor-pointer items-center justify-between gap-4"
                    >
                      <span className="text-sm font-medium">Include Image</span>
                      <Switch
                        id={`template-image-${String(key)}`}
                        disabled={!editing || !tpl.enabled}
                        checked={!!tpl.include_image}
                        onCheckedChange={(v) => updateTemplate(key, { include_image: v })}
                        className="cursor-pointer"
                      />
                    </label>
                  )}

                  {unknownVars.length > 0 && (
                    <p className="text-xs text-red-500">Unknown variable(s): {unknownVars.join(", ")}</p>
                  )}
                </AccordionContent>
              </AccordionItem>
            );
          })}
        </Accordion>
      </PreferenceCard>
    </div>
  );
};
