"use client";

import { FaDiscord, FaGithub } from "react-icons/fa";

import Image from "next/image";
import Link from "next/link";

import { ReleaseNotesDialog } from "@/components/layout/app-release-notes";
import { MediuxLink } from "@/components/shared/mediux-link";

import { BUILD_COMMIT_SHORT, BUILD_INFO } from "@/lib/build-info";

import { useAppVersion } from "@/hooks/app-version";

type AppFooterProps = {
  version?: string;
};

export function AppFooter({ version = "dev" }: AppFooterProps) {
  // App Version Hooks
  const { latestVersion, showReleaseNotes, changelog, isNewerVersion, handleCloseReleaseNotes } =
    useAppVersion(version);

  const hasUpdate = !!latestVersion && isNewerVersion(latestVersion, version);
  const buildDetails = [
    BUILD_INFO.buildNumber && `Build ${BUILD_INFO.buildNumber}`,
    BUILD_COMMIT_SHORT && `commit ${BUILD_COMMIT_SHORT}`,
  ]
    .filter(Boolean)
    .join(", ");

  return (
    <footer className="w-full border-t border-border/60 px-4 py-3 md:px-12">
      <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-xs text-muted-foreground sm:justify-between">
        <span>
          © {new Date().getFullYear()} <MediuxLink />
        </span>

        <div className="flex items-center gap-3">
          {/* The version, and a newer one when there is one */}
          <Link
            href={`/change-log?currentVersion=${encodeURIComponent(version)}`}
            className="rounded-md px-1.5 py-1 tabular-nums transition-colors hover:text-foreground"
            title={buildDetails ? `Change log · ${buildDetails}` : "Change log"}
          >
            {version}
          </Link>
          {hasUpdate && (
            <Link
              href={`/change-log?currentVersion=${encodeURIComponent(version)}&updates=true&latestVersion=${encodeURIComponent(latestVersion)}`}
              className="inline-flex items-center gap-1.5 rounded-full bg-amber-500/15 px-2.5 py-1 font-medium text-amber-400 ring-1 ring-inset ring-amber-500/30 transition-colors hover:bg-amber-500/25"
              title={`What's new in ${latestVersion}`}
            >
              <span className="h-1.5 w-1.5 rounded-full bg-amber-400" />
              Update available · {latestVersion}
            </Link>
          )}

          <span className="h-4 w-px bg-border" aria-hidden />

          {/* Links */}
          <div className="flex items-center gap-0.5">
            <FooterIconLink href="https://mediux.io" label="MediUX">
              <span className="relative h-4 w-4">
                <Image src="/mediux_logo.svg" alt="" fill className="object-contain" />
              </span>
            </FooterIconLink>
            <FooterIconLink href="https://discord.gg/YAKzwKPwyw" label="Discord">
              <FaDiscord className="h-4 w-4" />
            </FooterIconLink>
            <FooterIconLink href="https://github.com/mediux-team/aura" label="GitHub">
              <FaGithub className="h-4 w-4" />
            </FooterIconLink>
          </div>
        </div>
      </div>
      <ReleaseNotesDialog
        open={showReleaseNotes}
        onOpenChange={handleCloseReleaseNotes}
        changelog={changelog}
        version={version}
      />
    </footer>
  );
}

// A footer link shown as its icon, opening in a new tab
function FooterIconLink({ href, label, children }: { href: string; label: string; children: React.ReactNode }) {
  return (
    <Link
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={label}
      title={label}
      className="inline-flex h-8 w-8 items-center justify-center rounded-md transition-colors hover:bg-muted/60 hover:text-foreground"
    >
      {children}
    </Link>
  );
}

export default AppFooter;
