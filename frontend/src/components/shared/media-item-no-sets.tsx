import { mediuxTitleURL, useMediuxSiteLink } from "@/helper/mediux-links";
import { ExternalLink, ImageOff } from "lucide-react";

import { Button } from "@/components/ui/button";
import { H3, Lead } from "@/components/ui/typography";

import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";

// Shown in place of the sets when MediUX has none for the item
export function MediaItemNoSets({
  title,
  itemType,
  tmdbID,
  ignoredMode,
}: {
  title: string;
  itemType: string;
  tmdbID: string;
  ignoredMode: string;
}) {
  const site = useMediuxSiteLink();
  const setup = useOnboardingStore((state) => state.status?.current_setup);

  // Ignored until a set is made, it's checked by the Check Items for New Sets job
  const waitingForSet = ignoredMode === "until-set-available" || ignoredMode === "until-new-set-available";
  const checking = setup?.jobs?.handle_temp_ignored_items?.enabled !== false;
  const notifications = setup?.notifications;
  const notified =
    !!notifications?.enabled &&
    !!notifications.providers?.some((provider) => provider.enabled) &&
    !!notifications.templates?.new_sets_available_for_ignored_items?.enabled;

  return (
    <div className="mx-auto mt-10 flex w-full max-w-md flex-col items-center rounded-lg bg-muted/50 p-4 text-center">
      <div className="mb-1 flex items-center justify-center gap-2">
        <ImageOff className="h-5 w-5 text-muted-foreground" />
        <H3 className="text-lg">No sets yet</H3>
      </div>
      <Lead className="mt-2 text-sm text-muted-foreground">MediUX doesn't have any sets for '{title}' yet.</Lead>
      {waitingForSet && (
        <Lead className="mt-2 text-sm text-muted-foreground">
          {!checking
            ? "It's ignored until a set is available, but Check Items for New Sets is turned off in Settings, so aura won't see when one is made."
            : notified
              ? "When one is made, aura stops ignoring it and sends you a notification."
              : "When one is made, aura stops ignoring it."}
        </Lead>
      )}
      <Button asChild variant="outline" className="mt-4">
        <a href={mediuxTitleURL(site, itemType, tmdbID)} target="_blank" rel="noopener noreferrer">
          <ExternalLink className="h-4 w-4" />
          Check on MediUX
        </a>
      </Button>
    </div>
  );
}
