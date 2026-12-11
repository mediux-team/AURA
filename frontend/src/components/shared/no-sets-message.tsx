import { mediuxTitleURL, useMediuxSiteLink } from "@/helper/mediux-links";
import { ImageOff } from "lucide-react";

import { MediuxLogo } from "@/components/shared/mediux-logo";
import { Button } from "@/components/ui/button";
import { H3, Lead } from "@/components/ui/typography";

import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";

// Shown in place of the sets when MediUX has none for a media item or collection
export function NoSetsMessage({
  title,
  itemType,
  tmdbID,
  ignoredMode = "",
}: {
  title: string;
  itemType: "movie" | "show" | "collection" | string;
  tmdbID: string; // Empty for a collection whose movies aren't in a TMDB collection
  ignoredMode?: string;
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
      <Lead className="mt-2 text-sm text-muted-foreground">
        {tmdbID
          ? `MediUX doesn't have any sets for '${title}' yet.`
          : `MediUX finds collection sets by TMDB collection, and none of the movies in '${title}' are in one.`}
      </Lead>
      {waitingForSet && (
        <Lead className="mt-2 text-sm text-muted-foreground">
          {!checking
            ? "It's ignored until a set is available, but Check Items for New Sets is turned off in Settings, so aura won't see when one is made."
            : notified
              ? "When one is made, aura stops ignoring it and sends you a notification."
              : "When one is made, aura stops ignoring it."}
        </Lead>
      )}
      {tmdbID && (
        <Button asChild variant="outline" className="mt-4">
          <a href={mediuxTitleURL(site, itemType, tmdbID)} target="_blank" rel="noopener noreferrer">
            <MediuxLogo className="size-3.5" />
            Check on MediUX
          </a>
        </Button>
      )}
    </div>
  );
}
