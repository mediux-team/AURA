import type { ItemPageLink } from "@/services/mediaserver/get-media-item-details";
import { AlertTriangle, ExternalLink } from "lucide-react";

import { Button } from "@/components/ui/button";
import { H3, Lead } from "@/components/ui/typography";

// How to give an item a TMDB ID on each media server
const fixSteps: Record<string, string> = {
  Plex: "In Plex, open the item's ⋯ menu, choose Fix Match and pick the right match.",
  Jellyfin:
    "In Jellyfin, open the item's ⋯ menu, choose Identify and pick the right match, or add its TMDB ID in Edit Metadata.",
  Emby: "In Emby, open the item's ⋯ menu, choose Identify and pick the right match, or add its TMDB ID in Edit Metadata.",
  Silo: "In Silo, match the item to the right title so it has a TMDB ID.",
};

// Shown in place of the sets for an item without a TMDB ID
export function MediaItemWithoutTMDB({
  serverType,
  itemPageLinks,
}: {
  serverType: string;
  itemPageLinks: ItemPageLink[];
}) {
  const link = itemPageLinks.find((l) => l.main);
  return (
    <div className="mx-auto mt-10 flex w-full max-w-md flex-col items-center rounded-lg bg-yellow-500/10 p-4 text-center">
      <div className="mb-1 flex items-center justify-center gap-2">
        <AlertTriangle className="h-5 w-5 text-yellow-500" />
        <H3 className="text-lg text-yellow-500">This item doesn't have a TMDB ID</H3>
      </div>
      <Lead className="mt-2 text-sm text-muted-foreground">
        aura finds sets by TMDB ID, so it can't show sets for this item or save it.
      </Lead>
      <Lead className="mt-2 text-sm text-muted-foreground">
        {fixSteps[serverType] ?? "On your media server, match the item to the right title so it has a TMDB ID."} Then
        refresh the library on the Media Items page.
      </Lead>
      {link && (
        <Button asChild variant="outline" className="mt-4">
          <a href={link.url} target="_blank" rel="noopener noreferrer">
            <ExternalLink className="h-4 w-4" />
            Open in {link.server_name}
          </a>
        </Button>
      )}
    </div>
  );
}
