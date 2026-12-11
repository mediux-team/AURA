import { useEffect } from "react";
import { useNavigate } from "react-router";

import { useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import { useHomePage } from "@/hooks/home-page";

// Opens the home page chosen in User Preferences, once the saved preferences and the app status have loaded.
// Setup opens instead when aura isn't set up yet.
export default function RootPage() {
  const navigate = useNavigate();
  const homePage = useHomePage();
  const preferencesLoaded = useUserPreferencesStore((state) => state.hasHydrated);
  const statusLoaded = useOnboardingStore((state) => state.hasHydrated);
  const status = useOnboardingStore((state) => state.status);
  const statusError = useOnboardingStore((state) => state.error);

  useEffect(() => {
    if (!preferencesLoaded || !statusLoaded) return;
    if (!status && !statusError) return;
    navigate(status?.needs_setup ? "/onboarding" : homePage.href, { replace: true });
  }, [preferencesLoaded, statusLoaded, status, statusError, homePage.href, navigate]);

  return null;
}
