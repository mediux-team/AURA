import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";

// The MediUX site aura links to, from the backend
export const useMediuxSiteLink = () =>
  useOnboardingStore((state) => state.status?.mediux_site_link) || "https://mediux.io";

// mediuxSetURL is a set's or boxset's page on MediUX
export const mediuxSetURL = (site: string, setType: string, setID: string) =>
  setType === "boxset" ? `${site}/boxsets/${setID}` : `${site}/sets/${setID}`;

// mediuxTitleURL is a show's, movie's or collection's page on MediUX
export const mediuxTitleURL = (site: string, itemType: string, tmdbID: string) => `${site}/${itemType}s/${tmdbID}`;

// mediuxCreatorURL is a creator's page on MediUX
export const mediuxCreatorURL = (site: string, username: string) =>
  `${site}/users/${encodeURIComponent(username.toLowerCase())}`;
