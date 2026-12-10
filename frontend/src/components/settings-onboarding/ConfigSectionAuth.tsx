import { GenerateAPIKey } from "@/services/auth/api-key";
import {
  AlertTriangle,
  Check,
  Copy,
  Fingerprint,
  KeyRound,
  Loader2,
  Plus,
  Settings2,
  ShieldCheck,
  Trash2,
} from "lucide-react";
import { toast } from "sonner";

import React, { useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router";

import {
  PreferenceBlock,
  PreferenceCard,
  PreferenceRow,
  PreferenceSwitch,
} from "@/components/settings-onboarding/preference-card";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { cn } from "@/lib/cn";

import type { AppConfigAuth } from "@/types/config/config";

interface ConfigSectionAuthProps {
  value: AppConfigAuth;
  editing: boolean;
  dirtyFields?: { enabled?: boolean; password_enabled?: boolean; password?: boolean };
  onChange: <K extends keyof AppConfigAuth>(field: K, value: AppConfigAuth[K]) => void;
  errorsUpdate?: (errors: Partial<Record<keyof AppConfigAuth, string>>) => void;
  // Whether a global API key has already been generated. The key itself is never sent to the
  // frontend - only this boolean, computed server-side.
  apiKeyConfigured?: boolean;
}

const hashRegex = /^\$argon2id\$v=\d+\$m=\d+,t=\d+,p=\d+\$[A-Za-z0-9+/=]+\$[A-Za-z0-9+/=]+$/;

const parseCommaList = (v: string): string[] =>
  v
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);

// CommaListInput edits a list as comma separated text
function CommaListInput({
  id,
  value,
  disabled,
  placeholder,
  onChange,
}: {
  id: string;
  value: string[] | undefined;
  disabled?: boolean;
  placeholder?: string;
  onChange: (list: string[]) => void;
}) {
  const listText = (value || []).join(", ");
  const [text, setText] = useState(listText);
  // Show the saved list again when it changes elsewhere (e.g. after saving)
  useEffect(() => setText(listText), [listText]);
  return (
    <Input
      id={id}
      disabled={disabled}
      placeholder={placeholder}
      value={text}
      onChange={(e) => setText(e.target.value)}
      onBlur={() => {
        const list = parseCommaList(text);
        setText(list.join(", "));
        if (list.join(",") !== (value || []).join(",")) onChange(list);
      }}
    />
  );
}

const OIDC_CALLBACK_PATH = "/api/auth/oidc/callback";

// withCallbackPath adds the callback path to an aura address, e.g. https://aura.example.com
const withCallbackPath = (url: string) => {
  const trimmed = url.trim().replace(/\/+$/, "");
  if (!trimmed || trimmed.endsWith(OIDC_CALLBACK_PATH)) return trimmed;
  // Finish a callback path that was only partly typed
  const partial = ["/api/auth/oidc", "/api/auth", "/api"].find((part) => trimmed.endsWith(part));
  return (partial ? trimmed.slice(0, -partial.length) : trimmed) + OIDC_CALLBACK_PATH;
};

// RedirectURLsInput edits the Redirect URLs, one per row
function RedirectURLsInput({
  value,
  disabled,
  onChange,
}: {
  value: string[] | undefined;
  disabled?: boolean;
  onChange: (list: string[]) => void;
}) {
  // Always show at least one row to type in
  const urls = value && value.length > 0 ? value : [""];
  const updateURL = (idx: number, url: string) => onChange(urls.map((u, i) => (i === idx ? url : u)));
  return (
    <div className="space-y-2">
      {urls.map((url, idx) => (
        <div key={idx} className="flex items-center gap-2">
          <Input
            id={idx === 0 ? "oidc-redirect" : undefined}
            disabled={disabled}
            placeholder={idx === 0 ? "https://aura.example.com" : "http://192.168.1.10:3000"}
            value={url}
            onChange={(e) => updateURL(idx, e.target.value)}
            onBlur={() => {
              const withPath = withCallbackPath(url);
              if (withPath !== url) updateURL(idx, withPath);
            }}
          />
          {!disabled && urls.length > 1 && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label="Remove Redirect URL"
              onClick={() => onChange(urls.filter((_, i) => i !== idx))}
            >
              <Trash2 className="h-4 w-4" />
            </Button>
          )}
        </div>
      ))}
      {!disabled && (
        <Button type="button" variant="outline" size="sm" onClick={() => onChange([...urls, ""])}>
          <Plus className="h-4 w-4 mr-1" />
          Add Redirect URL
        </Button>
      )}
    </div>
  );
}

const SESSION_COOKIE_SECURE_OPTIONS = [
  { value: "auto", label: "Auto", description: "Secure when aura is opened over HTTPS" },
  { value: "always", label: "Always", description: "Always secure (aura is only used over HTTPS)" },
  { value: "never", label: "Never", description: "Never secure (e.g. aura is only used over HTTP)" },
];

export const ConfigSectionAuth: React.FC<ConfigSectionAuthProps> = ({
  value,
  editing,
  dirtyFields = {},
  onChange,
  errorsUpdate,
  apiKeyConfigured = false,
}) => {
  const prevErrorRef = useRef<string>("");

  // API key generation is out-of-band from the editable config diff/save flow - it's its own
  // dedicated endpoint, not a field that gets typed and saved with everything else.
  const [keyConfigured, setKeyConfigured] = useState(apiKeyConfigured);
  const [generatedKey, setGeneratedKey] = useState<string | null>(null);
  const [generating, setGenerating] = useState(false);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    setKeyConfigured(apiKeyConfigured);
  }, [apiKeyConfigured]);

  const handleGenerateKey = async () => {
    setGenerating(true);
    setCopied(false);
    try {
      const resp = await GenerateAPIKey();
      if (resp.status === "error" || !resp.data?.api_key) {
        toast.error(resp.error?.message || "Failed to generate API key");
        return;
      }
      setGeneratedKey(resp.data.api_key);
      setKeyConfigured(true);
      toast.success(keyConfigured ? "API key regenerated - the previous key is now invalid" : "API key generated");
    } finally {
      setGenerating(false);
    }
  };

  const handleCopyKey = async () => {
    if (!generatedKey) return;
    await navigator.clipboard.writeText(generatedKey);
    setCopied(true);
  };

  // Validation
  const errors = useMemo<Partial<Record<keyof AppConfigAuth, string>>>(() => {
    const errs: Partial<Record<keyof AppConfigAuth, string>> = {};
    // Login Method Errors
    if (value.enabled && !value.password_enabled && !value.oidc?.enabled) {
      errs.password_enabled = "Turn on the password or Single Sign-On, so there is a way to log in.";
    }
    // Password Errors
    if (value.enabled && value.password_enabled) {
      const password = value.password.trim();
      if (password.length === 0) {
        errs.password = "Password hash is required when password login is enabled.";
      } else if (!password.startsWith("***") && !hashRegex.test(password)) {
        // A masked value is the saved hash, which aura keeps
        errs.password = "Invalid Argon2id hash format.";
      }
    }
    return errs;
  }, [value.enabled, value.password_enabled, value.password, value.oidc?.enabled]);

  // Emit errors upward
  useEffect(() => {
    if (!errorsUpdate) return;
    const serialized = JSON.stringify(errors);
    if (serialized === prevErrorRef.current) return;
    prevErrorRef.current = serialized;
    errorsUpdate(errors);
  }, [errors, errorsUpdate]);

  const oidc = value.oidc;
  const oidcAllowlistEmpty = (oidc?.allowed_emails?.length ?? 0) === 0 && (oidc?.allowed_domains?.length ?? 0) === 0;

  const updateOidc = <K extends keyof NonNullable<AppConfigAuth["oidc"]>>(
    field: K,
    fieldValue: NonNullable<AppConfigAuth["oidc"]>[K]
  ) => {
    onChange("oidc", { ...oidc, [field]: fieldValue });
  };

  return (
    <div className="space-y-5">
      <PreferenceCard icon={ShieldCheck} title="Login" invalid={!!errors.password_enabled || !!errors.password}>
        <PreferenceSwitch
          label="Enabled"
          description="Turn on authentication to require a login to use aura."
          checked={value.enabled}
          onCheckedChange={(c) => onChange("enabled", c)}
          disabled={!editing}
          dirty={dirtyFields.enabled}
        />
        <PreferenceSwitch
          label="Password Enabled"
          help="Log in with a password. Turn it off to only use Single Sign-On, the password field is then removed from the login page."
          checked={value.password_enabled}
          onCheckedChange={(c) => onChange("password_enabled", c)}
          disabled={!editing}
          dirty={dirtyFields.password_enabled}
          error={errors.password_enabled}
        />
        {value.password_enabled && (
          <PreferenceRow
            label="Argon2id Password Hash"
            help={
              <>
                The Argon2id hash of your password. You can make one on a site like{" "}
                <Link
                  className="text-primary hover:underline"
                  to="https://argon2.online/"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  Argon2.Online
                </Link>
                .
              </>
            }
            htmlFor="auth-hash"
            dirty={dirtyFields.password}
            error={errors.password}
            stacked
          >
            <Input
              id="auth-hash"
              disabled={!editing}
              placeholder="$argon2id$v=19$m=65536,t=3,p=1$..."
              type="text"
              value={value.password}
              onChange={(e) => onChange("password", e.target.value)}
              className={cn("font-mono text-xs sm:text-sm", dirtyFields.password && "border-amber-500")}
            />
          </PreferenceRow>
        )}
      </PreferenceCard>

      <PreferenceCard
        icon={Fingerprint}
        title="Single Sign-On"
        help="Log in with an OpenID Connect identity provider, like Authelia, Pocket ID or Authentik."
      >
        <PreferenceSwitch
          label="Single Sign-On (OIDC)"
          checked={oidc?.enabled ?? false}
          onCheckedChange={(c) => updateOidc("enabled", c)}
          disabled={!editing}
        />

        {oidc?.enabled && (
          <>
            <PreferenceRow label="Issuer URL" htmlFor="oidc-issuer" stacked>
              <Input
                id="oidc-issuer"
                disabled={!editing}
                placeholder="https://idp.example.com"
                value={oidc.issuer_url || ""}
                onChange={(e) => updateOidc("issuer_url", e.target.value)}
              />
            </PreferenceRow>
            <div className="grid sm:grid-cols-2 sm:divide-x sm:divide-border/50 max-sm:divide-y max-sm:divide-border/50">
              <PreferenceRow label="Client ID" htmlFor="oidc-client-id" stacked>
                <Input
                  id="oidc-client-id"
                  disabled={!editing}
                  value={oidc.client_id || ""}
                  onChange={(e) => updateOidc("client_id", e.target.value)}
                />
              </PreferenceRow>
              <PreferenceRow label="Client Secret" htmlFor="oidc-client-secret" stacked>
                <Input
                  id="oidc-client-secret"
                  disabled={!editing}
                  type="password"
                  value={oidc.client_secret || ""}
                  onChange={(e) => updateOidc("client_secret", e.target.value)}
                />
              </PreferenceRow>
            </div>
            <PreferenceRow
              label="Redirect URLs"
              description="One for each address you open aura at."
              help={
                <>
                  One for each address you open aura at, like a domain and an IP address. aura adds{" "}
                  <code>{OIDC_CALLBACK_PATH}</code> to the end. Register each full URL as an allowed redirect URI with
                  your identity provider.
                </>
              }
              htmlFor="oidc-redirect"
              stacked
            >
              <RedirectURLsInput
                disabled={!editing}
                value={oidc.redirect_urls}
                onChange={(list) => updateOidc("redirect_urls", list)}
              />
            </PreferenceRow>
            <PreferenceRow
              label="Allowed Emails"
              help="Only these accounts can log in. Separate them with commas."
              htmlFor="oidc-allowed-emails"
              stacked
            >
              <CommaListInput
                id="oidc-allowed-emails"
                disabled={!editing}
                placeholder="you@example.com, other@example.com"
                value={oidc.allowed_emails}
                onChange={(list) => updateOidc("allowed_emails", list)}
              />
            </PreferenceRow>
            <PreferenceRow
              label="Allowed Domains"
              help="Any account with an email at these domains can log in."
              htmlFor="oidc-allowed-domains"
              stacked
            >
              <CommaListInput
                id="oidc-allowed-domains"
                disabled={!editing}
                placeholder="example.com"
                value={oidc.allowed_domains}
                onChange={(list) => updateOidc("allowed_domains", list)}
              />
              {oidcAllowlistEmpty && (
                <Alert variant="destructive" className="mt-3">
                  <AlertTriangle className="h-4 w-4" />
                  <AlertTitle>No email/domain restriction configured</AlertTitle>
                  <AlertDescription>
                    Any user who can successfully authenticate with this identity provider will be granted full access
                    to this app.
                  </AlertDescription>
                </Alert>
              )}
            </PreferenceRow>
          </>
        )}
      </PreferenceCard>

      <PreferenceCard
        icon={KeyRound}
        title="API Key"
        help={
          <>
            For integrations that use the aura API. You can try it out in the{" "}
            <a
              href="/swagger/index.html"
              target="_blank"
              rel="noopener noreferrer"
              className="text-primary hover:underline"
            >
              API docs
            </a>
            .
          </>
        }
        action={
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={generating}
            onClick={handleGenerateKey}
            className="cursor-pointer"
          >
            {generating && <Loader2 className="h-4 w-4 animate-spin" />}
            {keyConfigured ? "Regenerate" : "Generate"} Key
          </Button>
        }
      >
        <PreferenceBlock>
          {generatedKey ? (
            <Alert>
              <AlertTitle>Copy this key now - it won't be shown again</AlertTitle>
              <AlertDescription>
                <div className="mt-2 flex items-center gap-2">
                  <code className="flex-1 break-all rounded bg-muted px-2 py-1 text-xs">{generatedKey}</code>
                  <Button type="button" size="sm" variant="outline" onClick={handleCopyKey} className="cursor-pointer">
                    {copied ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
                  </Button>
                </div>
              </AlertDescription>
            </Alert>
          ) : (
            <p className="text-sm text-muted-foreground">
              {keyConfigured
                ? "A key has been generated. It's only shown once, so regenerate it if you lost it."
                : "No API key has been generated yet."}
            </p>
          )}
        </PreferenceBlock>
      </PreferenceCard>

      <PreferenceCard icon={Settings2} title="Advanced" description="Most setups don't need these.">
        <PreferenceRow
          label="Session Cookie Secure"
          help="Whether the login cookie is only sent over HTTPS. Keep Auto unless logging in doesn't stick, like behind a reverse proxy that handles HTTPS."
          htmlFor="session-cookie-secure"
          stackOnPhones
        >
          <Select
            disabled={!editing}
            value={value.session_cookie_secure || "auto"}
            onValueChange={(v) => onChange("session_cookie_secure", v)}
          >
            <SelectTrigger id="session-cookie-secure" className="w-full cursor-pointer sm:w-44">
              <SelectValue>
                {SESSION_COOKIE_SECURE_OPTIONS.find(
                  (option) => option.value === (value.session_cookie_secure || "auto")
                )?.label ?? value.session_cookie_secure}
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              {SESSION_COOKIE_SECURE_OPTIONS.map((option) => (
                <SelectItem key={option.value} value={option.value} className="cursor-pointer">
                  {option.label} <span className="text-muted-foreground">- {option.description}</span>
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </PreferenceRow>

        {/* Only used with Auto */}
        {(value.session_cookie_secure || "auto") === "auto" && (
          <PreferenceSwitch
            id="trust-proxy-cookie-secure"
            label="Trust Reverse Proxy for HTTPS"
            help="Treat requests as HTTPS when the reverse proxy says so (X-Forwarded-Proto). Only turn this on if aura is behind a reverse proxy that sets this header."
            checked={!!value.trust_proxy_for_cookie_secure}
            onCheckedChange={(v) => onChange("trust_proxy_for_cookie_secure", v)}
            disabled={!editing}
          />
        )}

        <PreferenceRow
          label="Allowed Origins"
          help="Other websites allowed to call the aura API with your login, like a dashboard on another domain. Not needed to use aura normally."
          htmlFor="allowed-origins"
          stacked
        >
          <CommaListInput
            id="allowed-origins"
            disabled={!editing}
            placeholder="https://dashboard.example.com"
            value={value.allowed_origins}
            onChange={(list) => onChange("allowed_origins", list)}
          />
        </PreferenceRow>
      </PreferenceCard>
    </div>
  );
};
