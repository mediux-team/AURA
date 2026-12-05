"use client";

import { withoutEmptyFieldErrors } from "@/helper/validation/empty-field-errors";
import {
  GetMediuxAccount,
  type MediuxAccountStatus,
  SignOutOfMediux,
  StartMediuxSignIn,
} from "@/services/mediux/account";
import { ExternalLink } from "lucide-react";
import { toast } from "sonner";

import React, { useCallback, useEffect, useRef, useState } from "react";

import { ConnectionStatus, PreferenceCard, PreferenceRow } from "@/components/settings-onboarding/preference-card";
import { MediuxLink } from "@/components/shared/mediux-link";
import { MediuxLogoIcon } from "@/components/shared/mediux-logo-icon";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { cn } from "@/lib/cn";

import type { AppConfigMediux } from "@/types/config/config";

interface ConfigSectionMediuxProps {
  value: AppConfigMediux;
  editing: boolean;
  showActions?: boolean; // Show actions hidden while editing, as Settings is always editable
  hideEmptyFieldErrors?: boolean; // Don't turn the card red for empty fields during setup
  onConnectionVerifiedChange?: (verified: boolean, checking: boolean) => void; // Reports whether the connection has been checked and works
  configAlreadyLoaded: boolean;
  dirtyFields?: Partial<Record<keyof AppConfigMediux, boolean>>;
  onChange: <K extends keyof AppConfigMediux>(field: K, value: AppConfigMediux[K]) => void;
  errorsUpdate?: (errors: Partial<Record<keyof AppConfigMediux, string>>) => void;
}

const QUALITY_OPTIONS = ["optimized", "original"] as const;
const QUALITY_LABELS: Record<(typeof QUALITY_OPTIONS)[number], string> = {
  optimized: "Optimized",
  original: "Original",
};

// How often aura is asked if the code was approved
const SIGN_IN_POLL_MS = 3000;

export const ConfigSectionMediux: React.FC<ConfigSectionMediuxProps> = ({
  value,
  editing,
  hideEmptyFieldErrors = false,
  onConnectionVerifiedChange,
  dirtyFields = {},
  onChange,
  errorsUpdate,
}) => {
  const prevErrorsRef = useRef<string>("");
  const [account, setAccount] = useState<MediuxAccountStatus | null>(null);
  const [busy, setBusy] = useState(false);

  // Validation
  const errors = React.useMemo(() => {
    const errs: Partial<Record<keyof AppConfigMediux, string>> = {};
    if (!value.download_quality.trim()) errs.download_quality = "Select a download quality.";
    else if (!QUALITY_OPTIONS.includes(value.download_quality as (typeof QUALITY_OPTIONS)[number]))
      errs.download_quality = "Invalid quality option.";
    return errs;
  }, [value.download_quality]);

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

  const loadAccount = useCallback(async () => {
    const resp = await GetMediuxAccount();
    if (resp.status === "success" && resp.data) setAccount(resp.data);
    return resp.data;
  }, []);

  useEffect(() => {
    void loadAccount();
  }, [loadAccount]);

  // Signing in is optional, so the card is checked once the account is loaded
  useEffect(() => {
    onConnectionVerifiedChange?.(account !== null, account === null);
  }, [account, onConnectionVerifiedChange]);

  // Ask until the code is approved, denied or runs out
  const pending = account?.pending;
  useEffect(() => {
    if (!pending) return;
    const interval = setInterval(async () => {
      const status = await loadAccount();
      if (!status || status.pending) return;
      if (status.connected) toast.success(`Signed in to MediUX as ${status.username}`);
      else if (status.error) toast.error(status.error);
    }, SIGN_IN_POLL_MS);
    return () => clearInterval(interval);
  }, [pending, loadAccount]);

  const signIn = async () => {
    setBusy(true);
    const resp = await StartMediuxSignIn();
    setBusy(false);
    if (resp.status !== "success" || !resp.data?.pending) {
      toast.error(resp.error?.message || "Couldn't get a sign in code from MediUX");
      return;
    }
    setAccount(resp.data);
    window.open(resp.data.pending.verification_uri_complete, "_blank", "noopener,noreferrer");
  };

  const signOut = async () => {
    setBusy(true);
    const resp = await SignOutOfMediux();
    setBusy(false);
    if (resp.status !== "success") {
      toast.error(resp.error?.message || "Couldn't sign out of MediUX");
      return;
    }
    if (resp.data) setAccount(resp.data);
  };

  const status = !account ? "unknown" : account.connected ? "ok" : account.needs_reconnect ? "error" : "unknown";

  return (
    <PreferenceCard
      icon={MediuxLogoIcon}
      title="MediUX"
      status={
        <ConnectionStatus
          status={status}
          checking={account === null}
          labels={{ ok: "Signed in", error: "Sign in again", unknown: "Not signed in" }}
        />
      }
      invalid={Object.values(displayErrors).some(Boolean)}
    >
      <PreferenceRow
        label="Account"
        help={
          <>
            Optional. Sign in to use the creators you follow and hide on <MediuxLink />. aura doesn&apos;t need an
            account for anything else.
          </>
        }
        stacked
      >
        {pending ? (
          <div className="flex flex-col gap-3">
            <p className="text-sm text-muted-foreground">
              Approve aura on MediUX with this code. It works for 10 minutes.
            </p>
            <span className="font-mono text-2xl font-semibold tracking-widest">{pending.user_code}</span>
            <div className="flex flex-wrap gap-2">
              <Button asChild size="sm" className="cursor-pointer">
                <a href={pending.verification_uri_complete} target="_blank" rel="noopener noreferrer">
                  Open MediUX
                  <ExternalLink className="ml-1 h-3.5 w-3.5" />
                </a>
              </Button>
              <Button variant="outline" size="sm" disabled={busy} onClick={signOut} className="cursor-pointer">
                Cancel
              </Button>
            </div>
          </div>
        ) : account?.connected ? (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <Avatar className="h-8 w-8">
                {/* The avatar from signing in, as accounts without sets aren't in MediUX's list of creators */}
                <AvatarImage
                  src={
                    account.avatar_id
                      ? `/api/images/mediux/avatar?avatar_id=${encodeURIComponent(account.avatar_id)}`
                      : `/api/images/mediux/avatar?username=${encodeURIComponent(account.username ?? "")}`
                  }
                  alt=""
                />
                <AvatarFallback>{account.username?.slice(0, 1).toUpperCase()}</AvatarFallback>
              </Avatar>
              <span className="text-sm">
                Signed in as <span className="font-medium">{account.username}</span>
              </span>
            </div>
            <Button
              variant="outline"
              size="sm"
              disabled={!editing || busy}
              onClick={signOut}
              className="cursor-pointer"
            >
              Sign Out
            </Button>
          </div>
        ) : (
          <div className="flex flex-col gap-2">
            {account?.needs_reconnect && (
              <p className="text-sm text-destructive">
                <MediuxLink /> signed aura out of {account.username}. Sign in again.
              </p>
            )}
            {account?.error && <p className="text-sm text-destructive">{account.error}</p>}
            <div>
              <Button size="sm" disabled={!editing || busy} onClick={signIn} className="cursor-pointer">
                {busy ? "Getting a code..." : "Sign In to MediUX"}
              </Button>
            </div>
          </div>
        )}
      </PreferenceRow>

      <PreferenceRow
        label="Download Quality"
        help="Optimized images are smaller. Original images are the full quality, and the largest."
        htmlFor="mediux-download-quality-trigger"
        dirty={dirtyFields.download_quality}
        error={errors.download_quality}
        stackOnPhones
      >
        <Select
          disabled={!editing}
          value={value.download_quality}
          onValueChange={(v) => onChange("download_quality", v as AppConfigMediux["download_quality"])}
        >
          <SelectTrigger
            id="mediux-download-quality-trigger"
            className={cn("w-full cursor-pointer sm:w-44", dirtyFields.download_quality && "border-amber-500")}
          >
            <SelectValue placeholder="Select quality..." />
          </SelectTrigger>
          <SelectContent>
            {QUALITY_OPTIONS.map((q) => (
              <SelectItem key={q} value={q} className="cursor-pointer">
                {QUALITY_LABELS[q]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </PreferenceRow>
    </PreferenceCard>
  );
};
