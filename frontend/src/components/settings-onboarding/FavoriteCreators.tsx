"use client";

import { type CreatorSetCount, GetSavedSetCreators } from "@/services/database/creators";
import {
  DownloadFromFavoriteCreators,
  UpgradeSavedSets,
  upgradeSetsMessage,
} from "@/services/downloads/favorite-creators";
import { GetFollowedAndHiddenCreators } from "@/services/mediux/get-followed-hidden-creators";
import { HandleSearch } from "@/services/search/api-search";
import { ArrowDown, ArrowUp, BookmarkIcon, GripVertical, Heart, Library, Play, Plus, Star, X } from "lucide-react";
import { Reorder, useDragControls } from "motion/react";
import { toast } from "sonner";

import { useEffect, useState } from "react";

import Link from "next/link";

import { HelpTip, PreferenceCard, PreferenceSwitch } from "@/components/settings-onboarding/preference-card";
import { CreatorAvatar } from "@/components/shared/creator-avatar";
import { ConfirmDestructiveDialogActionButton } from "@/components/shared/dialog-destructive-action";
import { ChoiceChips } from "@/components/shared/filter-panel";
import { MediuxLink } from "@/components/shared/mediux-link";
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from "@/components/ui/accordion";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import type { MediuxCreatorInfo } from "@/types/mediux/mediux-creator-follow-hide";
import { DOWNLOAD_IMAGE_TYPE_OPTIONS, type TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS } from "@/types/ui-options";

// How long typing has to stop before asking for matching creators
const SUGGEST_DELAY_MS = 200;

const sameName = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

// Favorite creators ranked best first, shown when new items are downloaded automatically
export function FavoriteCreatorsCard() {
  const autoDownloadNewItems = useUserPreferencesStore((state) => state.autoDownloadNewItems);
  const setAutoDownloadNewItems = useUserPreferencesStore((state) => state.setAutoDownloadNewItems);
  const autoUpgradeSets = useUserPreferencesStore((state) => state.autoUpgradeSets);
  const setAutoUpgradeSets = useUserPreferencesStore((state) => state.setAutoUpgradeSets);
  const favoriteCreators = useUserPreferencesStore((state) => state.favoriteCreators);
  const setFavoriteCreators = useUserPreferencesStore((state) => state.setFavoriteCreators);
  const savedFavoriteCreators = useOnboardingStore(
    (state) => state.status?.current_setup?.user_preferences?.favorite_creators
  );

  // The creators followed on MediUX, as they are always favorites
  const [followed, setFollowed] = useState<string[]>([]);
  useEffect(() => {
    void GetFollowedAndHiddenCreators().then((response) =>
      setFollowed(
        (response.data?.creators ?? [])
          .filter((creator) => creator.follow && !creator.hide)
          .map((creator) => creator.username)
      )
    );
  }, []);
  const isFollowed = (username: string) => followed.some((name) => sameName(name, username));

  // Add followed creators last, once the list matches the saved one
  useEffect(() => {
    if (!autoDownloadNewItems || !savedFavoriteCreators) return;
    if (JSON.stringify(savedFavoriteCreators) !== JSON.stringify(favoriteCreators)) return;
    const missing = followed.filter((name) => !favoriteCreators.some((favorite) => sameName(favorite, name)));
    if (missing.length > 0) setFavoriteCreators([...favoriteCreators, ...missing]);
  }, [autoDownloadNewItems, followed, favoriteCreators, savedFavoriteCreators, setFavoriteCreators]);

  const [savedSetCreators, setSavedSetCreators] = useState<CreatorSetCount[]>([]);
  const [runningForAll, setRunningForAll] = useState(false);

  // Check the items that were already in the libraries
  const [upgradingSets, setUpgradingSets] = useState(false);
  const upgradeAllSets = async () => {
    setUpgradingSets(true);
    const response = await UpgradeSavedSets();
    setUpgradingSets(false);
    if (response.status === "error" || !response.data) {
      toast.error(response.error?.message || "Could not upgrade the saved sets");
      return;
    }
    toast.success(upgradeSetsMessage(response.data));
  };

  const runForAllItems = async () => {
    setRunningForAll(true);
    const response = await DownloadFromFavoriteCreators();
    setRunningForAll(false);
    if (response.status === "error" || !response.data) {
      toast.error(response.error?.message || "Could not check the items");
      return;
    }
    const { checked, queued, no_set } = response.data;
    toast.success(
      `Checked ${checked} ${checked === 1 ? "item" : "items"} without a saved set. ${queued} added to the Download Queue, ${no_set} had no set from your favorite creators.`
    );
  };

  // The creators of the saved sets, to suggest as favorites
  useEffect(() => {
    void GetSavedSetCreators().then((response) => setSavedSetCreators(response.data?.creators ?? []));
  }, []);

  // The list shown: "" for All Types, or an image type's own list
  const favoriteCreatorsByType = useUserPreferencesStore((state) => state.favoriteCreatorsByType);
  const setFavoriteCreatorsForType = useUserPreferencesStore((state) => state.setFavoriteCreatorsForType);
  const [listType, setListType] = useState<"" | TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS>("");
  const typeLabel = DOWNLOAD_IMAGE_TYPE_OPTIONS.find((option) => option.value === listType)?.label ?? "";
  // Undefined when the type uses All Types
  const shownList = listType ? favoriteCreatorsByType?.[listType] : favoriteCreators;
  const setShownList = (creators: string[] | null) =>
    listType ? setFavoriteCreatorsForType(listType, creators) : setFavoriteCreators(creators ?? []);

  const isListed = (username: string) => (shownList ?? []).some((name) => sameName(name, username));
  const savedSetSuggestions = shownList ? savedSetCreators.filter((creator) => !isListed(creator.username)) : [];

  const add = (username: string) => {
    if (!shownList || !username || isListed(username)) return;
    setShownList([...shownList, username]);
  };

  return (
    <PreferenceCard
      icon={Star}
      title="Favorite Creators"
      description="Download and upgrade sets from them automatically."
    >
      <PreferenceSwitch
        label="Automatically Download Images for New Items"
        description="For movies and shows added later."
        help="When a movie or show is added, the best set from your favorite creators is downloaded. The play button checks the items already in your libraries."
        checked={autoDownloadNewItems}
        onCheckedChange={setAutoDownloadNewItems}
      >
        {/* Run for the items already in the libraries, the dialog explains it */}
        <ConfirmDestructiveDialogActionButton
          variant="outline"
          className="h-8 gap-0.5 px-2 cursor-pointer hover:text-primary active:scale-95"
          onConfirm={runForAllItems}
          disabled={!autoDownloadNewItems || runningForAll || favoriteCreators.length === 0}
          title="Run for All Items?"
          description="Every movie and show without a saved set gets the best set from your favorite creators, added to the Download Queue. On a large library this can be a lot of downloads."
          confirmText="Run for All Items"
        >
          <Play className="h-3.5 w-3.5" />
          <Library className="h-4 w-4" />
          <span className="sr-only">Run for All Items</span>
        </ConfirmDestructiveDialogActionButton>
      </PreferenceSwitch>

      <PreferenceSwitch
        label="Automatically Upgrade Sets"
        description="When a higher ranked creator has a set."
        help="A saved set is replaced when a favorite creator ranked above its creator has a set for the item. Turn off Auto Upgrade on a saved set to keep it. The play button upgrades your saved sets now."
        checked={autoUpgradeSets}
        onCheckedChange={setAutoUpgradeSets}
      >
        {/* Upgrade the saved sets now, the dialog explains it */}
        <ConfirmDestructiveDialogActionButton
          variant="outline"
          className="h-8 gap-0.5 px-2 cursor-pointer hover:text-primary active:scale-95"
          onConfirm={upgradeAllSets}
          disabled={!autoUpgradeSets || upgradingSets || favoriteCreators.length === 0}
          title="Upgrade Saved Sets?"
          description="Every saved set is checked against your favorite creators. When a higher ranked creator has a set for the item, the new set replaces it, using your Download Defaults, and is added to the Download Queue. Sets with Auto Upgrade off are kept."
          confirmText="Upgrade Saved Sets"
        >
          <Play className="h-3.5 w-3.5" />
          <BookmarkIcon className="h-4 w-4" />
          <span className="sr-only">Upgrade Saved Sets</span>
        </ConfirmDestructiveDialogActionButton>
      </PreferenceSwitch>

      <div className="space-y-4 px-4 py-4 sm:px-5">
        {!autoDownloadNewItems && !autoUpgradeSets ? (
          <p className="text-sm text-muted-foreground">
            Turn one of these on to choose the creators whose sets are downloaded.
          </p>
        ) : (
          <>
            <div className="flex items-center gap-1">
              <h3 className="text-sm font-medium" id="favorite-creators">
                Your Favorite Creators
              </h3>
              <HelpTip label="Your Favorite Creators">
                <p>
                  Your favorite <MediuxLink /> creators, ranked best first. Rank 1 is your top creator. Drag a creator
                  or use the arrows to change the order.
                </p>
                <p>
                  Creators you follow on <MediuxLink /> are always favorites. To remove one, unfollow them on{" "}
                  <MediuxLink />.
                </p>
                <p>
                  Pick an image type to give it its own list, like one creator for posters and another for titlecards.
                  Only the creators in its list are used for that type, then the creators you follow. Collection posters
                  and backdrops use the Poster and Backdrop lists.
                </p>
              </HelpTip>
            </div>

            {/* The number is how many creators a type's own list has */}
            <ChoiceChips
              options={DOWNLOAD_IMAGE_TYPE_OPTIONS.map((option) => ({
                value: option.value,
                label: option.label,
                count: favoriteCreatorsByType?.[option.value]?.length,
              }))}
              value={listType}
              onChange={setListType}
              anyLabel="All Types"
            />

            {shownList ? (
              <>
                <CreatorSearchInput
                  key={listType}
                  isListed={isListed}
                  onAdd={add}
                  ariaLabel={listType ? `Add a favorite creator for ${typeLabel}s` : "Add a favorite creator"}
                />
                <RankedCreators
                  creators={shownList}
                  onChange={setShownList}
                  isFollowed={isFollowed}
                  empty="No favorite creators yet."
                />
                {listType && (
                  <Button variant="outline" size="sm" className="cursor-pointer" onClick={() => setShownList(null)}>
                    Use All Types for {typeLabel}s
                  </Button>
                )}
              </>
            ) : (
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg px-3 py-2 ring-1 ring-inset ring-border/60">
                <p className="text-sm text-muted-foreground">{typeLabel}s use the All Types list.</p>
                {/* Starts as a copy of the All Types list */}
                <Button
                  variant="outline"
                  size="sm"
                  className="cursor-pointer"
                  onClick={() => setShownList([...favoriteCreators])}
                  disabled={favoriteCreators.length === 0}
                >
                  Use a Different Order
                </Button>
              </div>
            )}

            {/* Suggestions from the saved sets */}
            {savedSetSuggestions.length > 0 && (
              <Accordion type="single" collapsible defaultValue="saved-set-creators">
                <AccordionItem value="saved-set-creators" className="border-b-0">
                  <AccordionTrigger className="cursor-pointer py-1 hover:no-underline">
                    <span className="flex items-center gap-2">
                      <span className="text-sm font-medium">Suggested from your saved sets</span>
                      <span className="rounded-full bg-muted px-1.5 py-0.5 text-[11px] font-medium text-muted-foreground">
                        {savedSetSuggestions.length}
                      </span>
                    </span>
                  </AccordionTrigger>
                  <AccordionContent className="pt-2 pb-0">
                    <ul className="grid grid-cols-1 gap-2 lg:grid-cols-2">
                      {savedSetSuggestions.map((creator) => (
                        <li
                          key={creator.username}
                          className="flex min-w-0 items-center gap-3 rounded-lg px-3 py-2 ring-1 ring-inset ring-border/60 transition-colors hover:bg-muted/40"
                        >
                          <CreatorAvatar username={creator.username} className="h-9 w-9 shrink-0" />
                          <div className="min-w-0 flex-1">
                            <Link
                              href={`/creator/${creator.username}`}
                              className="block truncate text-sm font-medium hover:text-primary hover:underline"
                            >
                              {creator.username}
                            </Link>
                            <p className="text-xs text-muted-foreground">
                              {creator.sets.toLocaleString()} saved {creator.sets === 1 ? "set" : "sets"}
                            </p>
                          </div>
                          <Button
                            variant="outline"
                            size="sm"
                            className="h-8 w-8 shrink-0 cursor-pointer gap-1 px-0 sm:w-auto sm:px-2.5"
                            onClick={() => add(creator.username)}
                            aria-label={`Add ${creator.username} to favorite creators`}
                            title={`Add ${creator.username}`}
                          >
                            <Plus className="h-3.5 w-3.5" />
                            <span className="hidden sm:inline">Add</span>
                          </Button>
                        </li>
                      ))}
                    </ul>
                  </AccordionContent>
                </AccordionItem>
              </Accordion>
            )}
          </>
        )}
      </div>
    </PreferenceCard>
  );
}

// Search MediUX creators to add one. Only MediUX creators can be added, so a typed name has to match one.
function CreatorSearchInput({
  isListed,
  onAdd,
  ariaLabel,
}: {
  isListed: (username: string) => boolean;
  onAdd: (username: string) => void;
  ariaLabel: string;
}) {
  const [input, setInput] = useState("");
  const [suggestions, setSuggestions] = useState<MediuxCreatorInfo[]>([]);

  // Suggest MediUX creators while typing
  useEffect(() => {
    const query = input.trim();
    if (!query) return;
    const timer = setTimeout(async () => {
      const response = await HandleSearch({
        searchQuery: query,
        searchMediaItems: false,
        searchCollectionItems: false,
        searchMediuxCreators: true,
        searchSavedSets: false,
      });
      setSuggestions(response.data?.mediux_creators ?? []);
    }, SUGGEST_DELAY_MS);
    return () => clearTimeout(timer);
  }, [input]);

  const shownSuggestions = input.trim() ? suggestions.filter((creator) => !isListed(creator.username)) : [];

  const add = (username: string) => {
    if (!username || isListed(username)) return;
    onAdd(username);
    setInput("");
    setSuggestions([]);
  };

  const addTyped = () => {
    const match = shownSuggestions.find((creator) => sameName(creator.username, input.trim()));
    if (match) add(match.username);
  };

  return (
    <div className="relative">
      <Input
        value={input}
        onChange={(e) => setInput(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            addTyped();
          }
        }}
        placeholder="Add a creator by MediUX username"
        aria-label={ariaLabel}
      />
      {shownSuggestions.length > 0 && (
        <div className="absolute z-20 mt-1 w-full overflow-hidden rounded-md border bg-background shadow-lg">
          {shownSuggestions.map((creator) => (
            <button
              key={creator.id || creator.username}
              type="button"
              className="flex w-full cursor-pointer items-center gap-2 px-3 py-2 text-left text-sm hover:bg-muted"
              onClick={() => add(creator.username)}
            >
              <CreatorAvatar username={creator.username} className="h-6 w-6" />
              <span className="truncate">{creator.username}</span>
              {creator.follow && (
                <span className="ml-auto">
                  <FollowedOnMediux />
                </span>
              )}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

// Creators ranked best first. Drag a creator or use the arrows to change the order. Followed creators can't be removed.
function RankedCreators({
  creators,
  onChange,
  isFollowed,
  empty,
}: {
  creators: string[];
  onChange: (creators: string[]) => void;
  isFollowed: (username: string) => boolean;
  empty: string;
}) {
  const move = (index: number, by: number) => {
    const next = [...creators];
    const [creator] = next.splice(index, 1);
    next.splice(index + by, 0, creator);
    onChange(next);
  };

  if (creators.length === 0) return <p className="text-sm text-muted-foreground">{empty}</p>;
  return (
    <Reorder.Group
      as="ol"
      axis="y"
      values={creators}
      onReorder={onChange}
      className="divide-y divide-border/50 rounded-lg ring-1 ring-inset ring-border/60"
    >
      {creators.map((username, index) => (
        <RankedCreator
          key={username}
          username={username}
          rank={index + 1}
          last={index === creators.length - 1}
          followed={isFollowed(username)}
          onMove={(by) => move(index, by)}
          onRemove={() => onChange(creators.filter((_, i) => i !== index))}
        />
      ))}
    </Reorder.Group>
  );
}

// One creator in a ranked list, dragged by its handle
function RankedCreator({
  username,
  rank,
  last,
  followed,
  onMove,
  onRemove,
}: {
  username: string;
  rank: number;
  last: boolean;
  followed: boolean;
  onMove: (by: number) => void;
  onRemove: () => void;
}) {
  const dragControls = useDragControls();
  return (
    <Reorder.Item
      value={username}
      dragListener={false}
      dragControls={dragControls}
      whileDrag={{ scale: 1.02, zIndex: 10 }}
      className="relative flex items-center gap-2 bg-background px-2 py-2 first:rounded-t-lg last:rounded-b-lg sm:gap-3 sm:px-3"
    >
      <button
        type="button"
        className="-mx-1 flex h-8 w-5 shrink-0 cursor-grab touch-none items-center justify-center text-muted-foreground hover:text-foreground active:cursor-grabbing"
        onPointerDown={(e) => dragControls.start(e)}
        aria-label={`Drag ${username} to change its rank`}
      >
        <GripVertical className="h-4 w-4" />
      </button>
      <span className="w-4 shrink-0 text-right text-sm font-semibold text-muted-foreground sm:w-6">{rank}</span>
      <CreatorAvatar username={username} className="h-8 w-8 shrink-0" />
      <Link href={`/creator/${username}`} className="min-w-0 truncate text-sm hover:text-primary hover:underline">
        {username}
      </Link>
      {followed && <FollowedOnMediux />}
      <div className="ml-auto flex shrink-0 items-center sm:gap-1">
        <Button
          variant="ghost"
          size="icon"
          className="h-7 w-7 cursor-pointer sm:h-8 sm:w-8"
          disabled={rank === 1}
          onClick={() => onMove(-1)}
          aria-label={`Move ${username} up`}
        >
          <ArrowUp className="h-4 w-4" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          className="h-7 w-7 cursor-pointer sm:h-8 sm:w-8"
          disabled={last}
          onClick={() => onMove(1)}
          aria-label={`Move ${username} down`}
        >
          <ArrowDown className="h-4 w-4" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          className="h-7 w-7 cursor-pointer text-destructive sm:h-8 sm:w-8"
          disabled={followed}
          title={followed ? "Followed on MediUX. Unfollow them on MediUX to remove them" : undefined}
          onClick={onRemove}
          aria-label={`Remove ${username}`}
        >
          <X className="h-4 w-4" />
        </Button>
      </div>
    </Reorder.Item>
  );
}

// A heart for a creator followed on MediUX
function FollowedOnMediux() {
  return (
    <span className="inline-flex shrink-0" title="Followed on MediUX">
      <Heart className="h-4 w-4 fill-pink-500 text-pink-500" aria-label="Followed on MediUX" />
    </span>
  );
}
