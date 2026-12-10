import { useEffect } from "react";
import { useNavigate } from "react-router";

import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import { useHomePage } from "@/hooks/home-page";

// Opens the home page chosen in User Preferences, once the saved preferences have loaded
export default function RootPage() {
  const navigate = useNavigate();
  const homePage = useHomePage();
  const preferencesLoaded = useUserPreferencesStore((state) => state.hasHydrated);
  const statusLoaded = useOnboardingStore((state) => state.hasHydrated);

  useEffect(() => {
    if (!preferencesLoaded || !statusLoaded) return;
    navigate(homePage.href, { replace: true });
  }, [preferencesLoaded, statusLoaded, homePage.href, navigate]);

  return null;
}
