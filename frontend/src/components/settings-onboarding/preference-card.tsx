"use client";

import { HelpCircle, Loader2 } from "lucide-react";

import React from "react";

import { PopoverHelp } from "@/components/shared/popover-help";
import { Card } from "@/components/ui/card";
import { Switch } from "@/components/ui/switch";

import { cn } from "@/lib/cn";

type IconComponent = React.ComponentType<{ className?: string }>;

// A ? button that shows more about a setting
export function HelpTip({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <PopoverHelp
      ariaLabel={`About ${label}`}
      className="w-72 space-y-2 text-sm leading-snug"
      trigger={
        <button
          type="button"
          aria-label={`About ${label}`}
          className="inline-flex h-5 w-5 shrink-0 cursor-help items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
        >
          <HelpCircle className="h-3.5 w-3.5" />
        </button>
      }
    >
      {children}
    </PopoverHelp>
  );
}

// A card of preferences, with an icon, a title and the rows below
export function PreferenceCard({
  icon: Icon,
  logo,
  title,
  description,
  status,
  help,
  action,
  invalid = false,
  highlighted = false,
  children,
  className,
}: {
  icon?: IconComponent;
  logo?: string; // Image shown instead of the icon
  title: string;
  description?: React.ReactNode;
  status?: React.ReactNode; // Shown next to the title
  help?: React.ReactNode; // More about the card, behind a ? button
  action?: React.ReactNode;
  invalid?: boolean; // Has errors
  highlighted?: boolean; // Has changes that aren't saved
  children?: React.ReactNode;
  className?: string;
}) {
  return (
    <Card
      className={cn(
        "gap-0 overflow-visible p-0 transition-colors",
        invalid ? "border-red-500" : highlighted ? "border-amber-500" : "border-primary/25",
        className
      )}
    >
      <div
        className={cn(
          "flex flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-5",
          children && "border-b border-border/60"
        )}
      >
        <div className="flex min-w-0 flex-[1_1_9rem] items-start gap-3">
          <span className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary ring-1 ring-inset ring-primary/25">
            {logo ? (
              <img src={logo} alt="" aria-hidden="true" className="h-4.5 w-4.5 object-contain" />
            ) : (
              Icon && <Icon className="h-4 w-4" />
            )}
          </span>
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
              <h3 className="font-semibold leading-tight">{title}</h3>
              {help && <HelpTip label={title}>{help}</HelpTip>}
              {status}
            </div>
            {description && <p className="mt-0.5 text-xs text-muted-foreground">{description}</p>}
          </div>
        </div>
        {action && <div className="flex max-w-full flex-wrap items-center gap-2">{action}</div>}
      </div>
      {children && <div className="divide-y divide-border/50">{children}</div>}
    </Card>
  );
}

// A preference with its label on the left and the control on the right, or below it when stacked
export function PreferenceRow({
  label,
  description,
  htmlFor,
  stacked = false,
  stackOnPhones = false,
  help,
  dirty = false,
  error,
  className,
  children,
}: {
  label: string;
  description?: React.ReactNode;
  htmlFor?: string;
  stacked?: boolean;
  stackOnPhones?: boolean; // The control goes below the label on phones, for wide controls
  help?: React.ReactNode; // More about the setting, behind a ? button
  dirty?: boolean; // Changed but not saved yet
  error?: React.ReactNode;
  className?: string;
  children: React.ReactNode;
}) {
  const errorText = error && <p className="mt-1 text-xs text-red-500">{error}</p>;
  return (
    <div
      className={cn(
        "rounded-md px-4 py-3.5 sm:px-5",
        stacked
          ? "space-y-3"
          : stackOnPhones
            ? "flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
            : "flex items-center justify-between gap-4",
        className
      )}
    >
      <div className="min-w-0">
        <div className="flex items-center gap-1">
          <label htmlFor={htmlFor} className={cn("text-sm font-medium", htmlFor && "cursor-pointer")}>
            {label}
            {dirty && (
              <span
                className="ml-1.5 inline-block h-1.5 w-1.5 rounded-full bg-amber-500 align-middle"
                title="Not saved yet"
              />
            )}
          </label>
          {help && <HelpTip label={label}>{help}</HelpTip>}
        </div>
        {description && <div className="mt-0.5 text-xs text-muted-foreground">{description}</div>}
        {!stacked && errorText}
      </div>
      {stacked ? (
        <div>
          {children}
          {errorText}
        </div>
      ) : (
        <div className={cn("flex shrink-0 items-center gap-2", stackOnPhones && "max-sm:w-full")}>{children}</div>
      )}
    </div>
  );
}

// A preference turned on or off
export function PreferenceSwitch({
  label,
  description,
  checked,
  onCheckedChange,
  disabled,
  help,
  dirty,
  error,
  id: idProp,
  children,
}: {
  label: string;
  description?: React.ReactNode;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
  help?: React.ReactNode;
  dirty?: boolean;
  error?: React.ReactNode;
  id?: string;
  children?: React.ReactNode; // Shown before the switch
}) {
  const generatedId = React.useId();
  const id = idProp ?? generatedId;
  return (
    <PreferenceRow label={label} description={description} htmlFor={id} help={help} dirty={dirty} error={error}>
      {children}
      <Switch
        id={id}
        checked={checked}
        onCheckedChange={onCheckedChange}
        disabled={disabled}
        className="cursor-pointer"
      />
    </PreferenceRow>
  );
}

// Free content inside a preference card, with the same padding as the rows
export function PreferenceBlock({ className, children }: { className?: string; children: React.ReactNode }) {
  return <div className={cn("px-4 py-3.5 sm:px-5", className)}>{children}</div>;
}

// A dashed box to add another item, like a media server or a notification provider
export function PreferenceAddBar({
  label,
  description,
  children,
}: {
  label: string;
  description?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <div className="flex flex-col gap-3 rounded-xl border border-dashed border-primary/30 border-border px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
      <div className="min-w-0">
        <p className="text-sm font-medium">{label}</p>
        {description && <p className="mt-0.5 text-xs text-muted-foreground">{description}</p>}
      </div>
      <div className="flex shrink-0 flex-wrap items-center gap-2">{children}</div>
    </div>
  );
}

export type ConnectionState = "ok" | "error" | "unknown";

const CONNECTION_LABELS: Record<ConnectionState, string> = {
  ok: "Connected",
  error: "Can't connect",
  unknown: "Not checked",
};

const CONNECTION_DOTS: Record<ConnectionState, string> = {
  ok: "bg-green-500",
  error: "bg-red-500",
  unknown: "bg-muted-foreground/50",
};

// Whether a connection works, shown next to a card's title
export function ConnectionStatus({
  status,
  checking = false,
  labels,
}: {
  status: ConnectionState;
  checking?: boolean;
  labels?: Partial<Record<ConnectionState | "checking", string>>;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset",
        checking
          ? "text-muted-foreground ring-border"
          : status === "ok"
            ? "bg-green-500/10 text-green-600 ring-green-500/30 dark:text-green-400"
            : status === "error"
              ? "bg-red-500/10 text-red-600 ring-red-500/30 dark:text-red-400"
              : "text-muted-foreground ring-border"
      )}
      role="status"
    >
      {checking ? (
        <Loader2 className="h-3 w-3 animate-spin" />
      ) : (
        <span className={cn("h-1.5 w-1.5 rounded-full", CONNECTION_DOTS[status])} />
      )}
      {checking ? (labels?.checking ?? "Checking...") : (labels?.[status] ?? CONNECTION_LABELS[status])}
    </span>
  );
}
