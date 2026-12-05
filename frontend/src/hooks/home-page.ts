import { DEFAULT_HOME_PAGE, HOME_PAGE_OPTIONS } from "@/lib/home-page";
import { useHasCollections } from "@/lib/stores/global-store-onboarding";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

// useHomePage is the page aura opens on. Collections uses the Dashboard when the media server has none.
export const useHomePage = () => {
  const homePage = useUserPreferencesStore((state) => state.homePage);
  const hasCollections = useHasCollections();
  const page = homePage === "collections" && !hasCollections ? DEFAULT_HOME_PAGE : homePage;
  return HOME_PAGE_OPTIONS.find((option) => option.value === page) ?? HOME_PAGE_OPTIONS[0];
};
