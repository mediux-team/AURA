import { Download, Film, Gauge, LayoutGrid, Library, MousePointerClick, Tv } from "lucide-react";

import React from "react";

import { FavoriteCreatorsCard } from "@/components/settings-onboarding/FavoriteCreators";
import { PreferenceCard, PreferenceRow, PreferenceSwitch } from "@/components/settings-onboarding/preference-card";
import { SegmentedControl, ToggleChips } from "@/components/shared/filter-panel";
import { MediuxLink } from "@/components/shared/mediux-link";
import { type DensityStep, useViewDensity } from "@/components/shared/view-density-context";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";

import { HOME_PAGE_OPTIONS, isHomePage } from "@/lib/home-page";
import { useHasCollections, useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import {
  DOWNLOAD_COLLECTION_IMAGE_TYPE_OPTIONS,
  DOWNLOAD_IMAGE_TYPE_OPTIONS,
  type TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS,
  type TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS,
} from "@/types/ui-options";

const plural = (label: string) => `${label}s`;

// The image types a library's items can have, all of them when the type isn't known yet
const imageTypesFor = (libraryType?: string) =>
  DOWNLOAD_IMAGE_TYPE_OPTIONS.filter(
    (option) => libraryType !== "movie" || option.value === "poster" || option.value === "backdrop"
  );

const SIMULTANEOUS_DOWNLOAD_OPTIONS = [1, 2, 3, 4, 5];

const DENSITY_OPTIONS: { value: DensityStep; label: string }[] = [
  { value: 0, label: "Compact" },
  { value: 1, label: "Comfortable" },
  { value: 2, label: "Spacious" },
];

export function UserPreferencesCard() {
  const downloadDefaults = useUserPreferencesStore((state) => state.downloadDefaults);
  const setDownloadDefaults = useUserPreferencesStore((state) => state.setDownloadDefaults);
  const showOnlyDownloadDefaults = useUserPreferencesStore((state) => state.showOnlyDownloadDefaults);
  const setShowOnlyDownloadDefaults = useUserPreferencesStore((state) => state.setShowOnlyDownloadDefaults);
  const showDateModified = useUserPreferencesStore((state) => state.showDateModified);
  const setShowDateModified = useUserPreferencesStore((state) => state.setShowDateModified);
  const rotateSearchHints = useUserPreferencesStore((state) => state.rotateSearchHints);
  const setRotateSearchHints = useUserPreferencesStore((state) => state.setRotateSearchHints);
  const defaultAddToDBOnly = useUserPreferencesStore((state) => state.defaultAddToDBOnly);
  const setDefaultAddToDBOnly = useUserPreferencesStore((state) => state.setDefaultAddToDBOnly);
  const defaultAutoAddNewCollectionItems = useUserPreferencesStore((state) => state.defaultAutoAddNewCollectionItems);
  const setDefaultAutoAddNewCollectionItems = useUserPreferencesStore(
    (state) => state.setDefaultAutoAddNewCollectionItems
  );
  const defaultAutoUpgrade = useUserPreferencesStore((state) => state.defaultAutoUpgrade);
  const setDefaultAutoUpgrade = useUserPreferencesStore((state) => state.setDefaultAutoUpgrade);
  const defaultCollectionAutoDownload = useUserPreferencesStore((state) => state.defaultCollectionAutoDownload);
  const setDefaultCollectionAutoDownload = useUserPreferencesStore((state) => state.setDefaultCollectionAutoDownload);
  const homePage = useUserPreferencesStore((state) => state.homePage);
  const setHomePage = useUserPreferencesStore((state) => state.setHomePage);

  // The collection image types only apply to media server collections
  const hasCollections = useHasCollections();

  const { densityStep, setDensityStep } = useViewDensity();

  const simultaneousDownloads = useUserPreferencesStore((state) => state.simultaneousDownloads);
  const setSimultaneousDownloads = useUserPreferencesStore((state) => state.setSimultaneousDownloads);
  // A value set in the config file is shown too
  const simultaneousOptions = [...new Set([...SIMULTANEOUS_DOWNLOAD_OPTIONS, simultaneousDownloads])]
    .sort((a, b) => a - b)
    .map((n) => ({ value: n, label: String(n) }));

  // The item and collection image types are picked apart, but saved in one list
  const itemTypes = downloadDefaults.filter(
    (type): type is TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS => !type.startsWith("collection_")
  );
  const collectionTypes = downloadDefaults.filter((type) => type.startsWith("collection_"));
  const setItemTypes = (types: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[]) =>
    setDownloadDefaults([...types, ...collectionTypes]);
  const setCollectionTypes = (types: TYPE_DOWNLOAD_DEFAULT_TYPE_OPTIONS[]) =>
    setDownloadDefaults([...itemTypes, ...types]);

  return (
    <div className="space-y-5">
      <PreferenceCard
        icon={Download}
        title="Download Defaults"
        help="The image types ticked when you download a set. Automatic downloads and upgrades use them too."
      >
        <PreferenceRow label="Default Image Types" description="Used for every library without its own." stacked>
          <ToggleChips
            options={DOWNLOAD_IMAGE_TYPE_OPTIONS.map((option) => ({
              value: option.value,
              label: plural(option.label),
            }))}
            values={itemTypes}
            onChange={setItemTypes}
            minSelected={1}
          />
        </PreferenceRow>

        {hasCollections && (
          <PreferenceRow
            label="Collection Images"
            help="A collection set's own poster and backdrop, for every library."
            stacked
          >
            <ToggleChips
              options={DOWNLOAD_COLLECTION_IMAGE_TYPE_OPTIONS.map((option) => ({
                value: option.value,
                label: plural(option.label),
              }))}
              values={collectionTypes}
              onChange={setCollectionTypes}
            />
          </PreferenceRow>
        )}

        <PreferenceRow label="Libraries" description="Give a library its own default image types." stacked>
          <LibraryDownloadDefaults mainItemTypes={itemTypes} />
        </PreferenceRow>
      </PreferenceCard>

      <PreferenceCard icon={Gauge} title="Downloads">
        <PreferenceRow
          label="Simultaneous Downloads"
          description="Images downloaded at once."
          help="How many images each download gets at once. The Download Queue also downloads this many sets at once."
          stackOnPhones
        >
          <SegmentedControl
            ariaLabel="Simultaneous Downloads"
            options={simultaneousOptions}
            value={simultaneousDownloads}
            onChange={setSimultaneousDownloads}
            className="w-64 max-sm:w-full"
          />
        </PreferenceRow>
      </PreferenceCard>

      <PreferenceCard icon={MousePointerClick} title="Download Window" description="What's turned on when it opens.">
        <PreferenceSwitch
          label="Add to Database Only"
          description="Save the sets without downloading any images."
          checked={defaultAddToDBOnly}
          onCheckedChange={setDefaultAddToDBOnly}
        />
        <PreferenceSwitch
          label="Auto Upgrade"
          description="Automatically upgrade sets to a higher ranked favorite creator."
          help="A higher ranked favorite creator can replace the set's images later, while Automatically Upgrade Sets is on."
          checked={defaultAutoUpgrade}
          onCheckedChange={setDefaultAutoUpgrade}
        />
        {hasCollections && (
          <PreferenceSwitch
            label="Auto Add New Collection Items"
            description="Movies added to a collection later get their images from the set."
            checked={defaultAutoAddNewCollectionItems}
            onCheckedChange={setDefaultAutoAddNewCollectionItems}
          />
        )}
        {hasCollections && (
          <PreferenceSwitch
            label="Auto Download Saved Collections"
            description={
              <>
                A collection&apos;s poster and backdrop get updates from <MediuxLink /> once you download them.
              </>
            }
            help="Each saved collection can be changed on the Saved Collections tab of the Saved Items page."
            checked={defaultCollectionAutoDownload}
            onCheckedChange={setDefaultCollectionAutoDownload}
          />
        )}
      </PreferenceCard>

      <PreferenceCard icon={LayoutGrid} title="Display">
        <PreferenceRow
          label="Home Page"
          description="The page aura opens on, and where the aura logo goes."
          help="Collections uses the Dashboard when your media server has no collections."
        >
          <Select value={homePage} onValueChange={(value) => isHomePage(value) && setHomePage(value)}>
            <SelectTrigger aria-label="Home Page" className="h-9 w-44 cursor-pointer">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {HOME_PAGE_OPTIONS.filter(
                (option) => option.value !== "collections" || hasCollections || homePage === "collections"
              ).map((option) => (
                <SelectItem key={option.value} value={option.value} className="cursor-pointer">
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </PreferenceRow>
        <PreferenceRow label="View Density" description="How crowded the view is." stackOnPhones>
          <SegmentedControl
            ariaLabel="View Density"
            options={DENSITY_OPTIONS}
            value={densityStep}
            onChange={setDensityStep}
            className="w-80 max-sm:w-full"
          />
        </PreferenceRow>
        <PreferenceSwitch
          label="Only Show Download Defaults"
          description="Hide sets without any of the item's Download Defaults."
          help="Hide sets without any of the item's Download Defaults. You can also change it in a page's filters."
          checked={showOnlyDownloadDefaults}
          onCheckedChange={setShowOnlyDownloadDefaults}
        />
        <PreferenceSwitch
          label="Show Date Modified"
          description={
            <>
              When each image last changed on <MediuxLink />, under the image.
            </>
          }
          checked={showDateModified}
          onCheckedChange={setShowDateModified}
        />
        <PreferenceSwitch
          label="Rotating Search Hints"
          description="The search bar cycles through what it searches, like Media Items and Creators. Off shows just Search."
          checked={rotateSearchHints}
          onCheckedChange={setRotateSearchHints}
        />
      </PreferenceCard>

      <FavoriteCreatorsCard />
    </div>
  );
}

// Each library of the main media server, using the main image types or its own
function LibraryDownloadDefaults({ mainItemTypes }: { mainItemTypes: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[] }) {
  const libraryDownloadDefaults = useUserPreferencesStore((state) => state.libraryDownloadDefaults);
  const setLibraryDownloadDefaults = useUserPreferencesStore((state) => state.setLibraryDownloadDefaults);
  const statusLibraries = useOnboardingStore((state) => state.status?.libraries);
  const configLibraries = useOnboardingStore((state) => state.status?.current_setup?.media_server?.libraries);

  // The libraries with their types once they're loaded, then any others in the config or with their own image types
  const libraries = React.useMemo(() => {
    const list: { title: string; type?: string }[] = (statusLibraries ?? []).map((library) => ({
      title: library.title,
      type: library.type,
    }));
    const extra = [
      ...(configLibraries ?? []).map((library) => library.title),
      ...Object.keys(libraryDownloadDefaults ?? {}),
    ];
    for (const title of extra) {
      if (title && !list.some((library) => library.title === title)) list.push({ title });
    }
    return list.sort((a, b) => a.title.localeCompare(b.title));
  }, [statusLibraries, configLibraries, libraryDownloadDefaults]);

  if (libraries.length === 0) {
    return <p className="text-sm text-muted-foreground">No libraries yet.</p>;
  }

  return (
    <ul className="divide-y divide-border/50 rounded-lg ring-1 ring-inset ring-border/60">
      {libraries.map((library) => {
        const own = libraryDownloadDefaults?.[library.title];
        const options = imageTypesFor(library.type);
        const mainTypes = mainItemTypes.filter((type) => options.some((option) => option.value === type));
        return (
          <LibraryRow
            key={library.title}
            title={library.title}
            type={library.type}
            options={options.map((option) => ({ value: option.value, label: plural(option.label) }))}
            own={own && own.length > 0 ? own : undefined}
            mainSummary={
              options
                .filter((option) => mainTypes.includes(option.value))
                .map((option) => plural(option.label))
                .join(", ") || "Nothing"
            }
            onChange={(types) => setLibraryDownloadDefaults(library.title, types)}
            // Start from the main image types this library can use
            initialTypes={mainTypes.length > 0 ? mainTypes : ["poster"]}
          />
        );
      })}
    </ul>
  );
}

function LibraryRow({
  title,
  type,
  options,
  own,
  mainSummary,
  initialTypes,
  onChange,
}: {
  title: string;
  type?: string;
  options: { value: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS; label: string }[];
  own?: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[];
  mainSummary: string;
  initialTypes: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[];
  onChange: (types: TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[] | null) => void;
}) {
  const id = React.useId();
  const Icon = type === "movie" ? Film : type === "show" ? Tv : Library;

  return (
    <li className="space-y-3 px-3 py-3">
      <div className="flex items-center gap-3">
        <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-muted/60 text-muted-foreground">
          <Icon className="h-3.5 w-3.5" />
        </span>
        <div className="min-w-0 flex-1">
          <label htmlFor={id} className="block cursor-pointer truncate text-sm font-medium">
            {title}
          </label>
          <p className="truncate text-xs text-muted-foreground">
            {own ? "Its own image types" : `Main image types: ${mainSummary}`}
          </p>
        </div>
        <span className="hidden text-xs text-muted-foreground sm:inline">Own types</span>
        <Switch
          id={id}
          checked={!!own}
          onCheckedChange={(checked) => onChange(checked ? initialTypes : null)}
          className="cursor-pointer"
          aria-label={`'${title}' has its own image types`}
        />
      </div>
      {own && (
        <div className="sm:pl-10">
          <ToggleChips
            options={options}
            values={own}
            onChange={(types) => onChange(types as TYPE_DOWNLOAD_IMAGE_TYPE_OPTIONS[])}
            minSelected={1}
          />
        </div>
      )}
    </li>
  );
}
