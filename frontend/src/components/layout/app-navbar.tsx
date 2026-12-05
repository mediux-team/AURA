"use client";

import { Logout } from "@/services/auth/logout";
import { subscribeToDownloadQueue } from "@/services/downloads/queue-stream";
import {
  Bookmark as BookmarkIcon,
  ChartColumn,
  ChevronLeft,
  ChevronRight,
  Clapperboard,
  Clock,
  FileCog as FileCogIcon,
  FlaskConical,
  LayoutDashboard,
  LayoutGrid,
  ListOrdered,
  LogOutIcon,
  Logs,
  type LucideIcon,
  MenuIcon,
  Sparkles,
} from "lucide-react";

import { useEffect, useRef, useState } from "react";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { DynamicSearch } from "@/components/layout/app-search-bar";
import { AuraLogo } from "@/components/layout/aura-logo";
import { ViewDensitySlider } from "@/components/shared/view-density-context";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

import { IS_DEV_BUILD } from "@/lib/build-info";
import { cn } from "@/lib/cn";
import { DeepResetAllStores } from "@/lib/stores/clear-all-stores";
import { useCollectionStore } from "@/lib/stores/global-store-collection-store";
import { useFailedDownloadsStore } from "@/lib/stores/global-store-failed-downloads";
import { useMediaStore } from "@/lib/stores/global-store-media-store";
import { useHasCollections, useOnboardingStore } from "@/lib/stores/global-store-onboarding";
import { useQueueWaitingStore } from "@/lib/stores/global-store-queue-waiting";
import { useSearchQueryStore } from "@/lib/stores/global-store-search-query";
import { useCollectionsPageStore } from "@/lib/stores/page-store-collections";
import { useDownloadQueuePageStore } from "@/lib/stores/page-store-download-queue";
import { useHomePageStore } from "@/lib/stores/page-store-home";
import { useMediaPageStore } from "@/lib/stores/page-store-media";
import { useSavedCollectionsPageStore } from "@/lib/stores/page-store-saved-collections";
import { useSavedSetsPageStore } from "@/lib/stores/page-store-saved-sets";

import { useAppVersion } from "@/hooks/app-version";
import { useHomePage } from "@/hooks/home-page";

type AppNavbarProps = {
  version?: string;
};

export function Navbar({ version = "dev" }: AppNavbarProps) {
  // Router
  const router = useRouter();

  // Pathname
  const pathName = usePathname();
  // Page Logic
  const isDashboardPage = pathName === "/dashboard" || pathName === "/dashboard/";
  const isMediaItemsPage = pathName === "/media-items" || pathName === "/media-items/";
  const isMediaPage = pathName === "/media-item" || pathName.startsWith("/media-item/");
  const isOnboardingPage = pathName === "/onboarding" || pathName === "/onboarding/";
  const isLoginPage = pathName === "/login" || pathName === "/login/";
  const isLogsPage = pathName === "/logs" || pathName === "/logs/";
  const isChangeLogPage = pathName === "/change-log" || pathName === "/change-log/";
  const isCollectionItemPage = pathName.startsWith("/collection-item") || pathName.startsWith("/collection-item/");
  const isAppLoadingPage = pathName === "/app-loading" || pathName === "/app-loading/";

  // Auth State
  const [isAuthed, setIsAuthed] = useState(false);

  // Logo state
  const [logoSrc, setLogoSrc] = useState("/aura_word_logo.svg");

  // Search States
  const { setSearchQuery } = useSearchQueryStore(); // Global store for search query

  // Home Page Store
  const {
    setCurrentPage,
    setFilteredLibraries,
    setFilterInDB,
    setFilterIgnored,
    setHasSetsAvailableFilter,
    setFilterWatching,
  } = useHomePageStore();
  const nextMediaItem = useHomePageStore((state) => state.nextMediaItem);
  const previousMediaItem = useHomePageStore((state) => state.previousMediaItem);

  // Collection Item Page Store
  const nextCollectionItem = useCollectionsPageStore((state) => state.nextCollectionItem);
  const previousCollectionItem = useCollectionsPageStore((state) => state.previousCollectionItem);

  // Onboarding Store
  const { fetchStatus } = useOnboardingStore();
  const status = useOnboardingStore((state) => state.status);
  const hasHydrated = useOnboardingStore((state) => state.hasHydrated);

  // Prevent repeated redirects while loading
  const hasRedirectedToLoadingRef = useRef(false);

  // Check if the screen is mobile
  const [isWideScreen, setIsWideScreen] = useState(false);

  // App Version Hook
  const { latestVersion, isNewerVersion } = useAppVersion(version);

  // Collections are hidden when the media server has none
  const hasCollections = useHasCollections();

  // The page chosen in User Preferences, where the logo goes
  const homePage = useHomePage();

  // Fetch onboarding/status on mount, and again whenever the route changes
  useEffect(() => {
    void fetchStatus();
  }, [fetchStatus, pathName]);

  // App Not Fully Loaded Redirect Logic
  useEffect(() => {
    if (!hasHydrated || !status) return;

    if (status.app_fully_loaded === false && status.needs_setup === false) {
      if (!isAppLoadingPage) {
        hasRedirectedToLoadingRef.current = true;
        router.replace("/app-loading");
      }
      return;
    }

    // Reset redirect lock once app is ready
    hasRedirectedToLoadingRef.current = false;
  }, [hasHydrated, status, isAppLoadingPage, router]);

  // Onboarding Redirect Logic
  useEffect(() => {
    if (!hasHydrated || !status) return;

    // Skip onboarding redirects while app is still loading
    if (status.app_fully_loaded === false && status.needs_setup === false) {
      if (!isAppLoadingPage && !hasRedirectedToLoadingRef.current) {
        router.replace("/app-loading");
      }
      return;
    }

    // If needs setup and not on onboarding page, redirect to onboarding
    if (status.needs_setup) {
      if (!isOnboardingPage && !isLogsPage && !isChangeLogPage) {
        router.replace("/onboarding");
      }
    } else {
      // If does not need setup and on onboarding page, redirect to home
      if (isOnboardingPage) {
        router.replace("/");
      }
    }
  }, [status, pathName, router, hasHydrated, isOnboardingPage, isLogsPage, isChangeLogPage, isAppLoadingPage]);

  // Change isWideScreen on window resize
  useEffect(() => {
    const handleResize = () => {
      setIsWideScreen(window.innerWidth >= 950);
    };
    handleResize();
    window.addEventListener("resize", handleResize);
    return () => window.removeEventListener("resize", handleResize);
  }, []);

  useEffect(() => {
    // Update the Logo based on the screen size
    setLogoSrc(isWideScreen ? "/aura_word_logo.svg" : "/aura_logo.svg");
  }, [isWideScreen]);

  useEffect(() => {
    document.title = status?.media_server_name ? `aura | ${status.media_server_name}` : "aura";
  }, [status?.media_server_name]);

  // On mount, check auth status
  useEffect(() => {
    if (status?.current_setup?.auth?.enabled === false) {
      setIsAuthed(true);
      return;
    }
    setIsAuthed(status !== null);
  }, [pathName, status]);

  // Going to a page from that page clears its search and filters
  const clearPageFilters: Record<string, () => void> = {
    "/media-items": () => {
      setCurrentPage(1);
      setFilteredLibraries([]);
      setFilterInDB("");
      setFilterIgnored("");
      setHasSetsAvailableFilter("");
      setFilterWatching(false);
    },
    "/saved-sets": () => {
      useSavedSetsPageStore.setState({
        currentPage: 1,
        filteredLibraries: [],
        filterAutoDownload: "",
        filteredCreators: [],
        filteredTypes: [],
        filterMultiSetOnly: false,
        filterMediaItemOnServer: "",
      });
      useSavedCollectionsPageStore.setState({
        currentPage: 1,
        filteredLibraries: [],
        filteredTypes: [],
        filterAutoDownload: "",
        filterOnServer: "",
        filteredCreators: [],
      });
    },
    "/collections": () => useCollectionsPageStore.setState({ currentPage: 1, filteredLibraries: [] }),
    "/download-queue": () => useDownloadQueuePageStore.getState().clearFilters(),
  };
  const handleNavClick = (href: string) => {
    const clear = clearPageFilters[href];
    if (clear && pathName.replace(/\/$/, "") === href) {
      setSearchQuery("");
      clear();
    }
    router.push(href);
  };

  // When clicking on the logo, clear the search and go to the home page
  const handleHomeClick = () => {
    if (!isAuthed) {
      router.push("/login");
      return;
    }
    setSearchQuery("");
    handleNavClick(homePage.href);
  };

  // Hide the menu when it would be empty
  // While the backend is starting, hide the menu and search
  const appLoading = !!status && !status.needs_setup && !status.app_fully_loaded;
  const appReady = !!status && !status.needs_setup && status.app_fully_loaded;
  const hasNewVersion = !appLoading && isNewerVersion(latestVersion ?? "", version);
  const showLogout = !appLoading && isAuthed && !!status?.current_setup.auth.enabled && !status?.auth_disabled_by_env;
  const menuHasItems = appReady || hasNewVersion || showLogout;

  // Failed downloads, kept current as Download Queue jobs finish
  const failedCount = useFailedDownloadsStore((state) => state.failedCount);
  const refreshFailedCount = useFailedDownloadsStore((state) => state.refreshFailedCount);
  // Jobs waiting to download, counted again shortly after the queue changes so a busy queue asks once
  const waitingCount = useQueueWaitingStore((state) => state.waitingCount);
  const refreshWaitingCount = useQueueWaitingStore((state) => state.refreshWaitingCount);
  useEffect(() => {
    if (!appReady || !isAuthed) return;
    void refreshFailedCount();
    void refreshWaitingCount();
    let waitingTimer: ReturnType<typeof setTimeout> | undefined;
    const countWaiting = () => {
      clearTimeout(waitingTimer);
      waitingTimer = setTimeout(() => void refreshWaitingCount(), 500);
    };
    const unsubscribe = subscribeToDownloadQueue({
      onJobFinished: () => {
        void refreshFailedCount();
        countWaiting();
      },
      // Jobs may have finished while the stream was closed
      onSnapshot: () => {
        void refreshFailedCount();
        countWaiting();
      },
      onJobAdded: countWaiting,
      onJobStarted: countWaiting,
      onJobRemoved: countWaiting,
      onQueueCleared: countWaiting,
    });
    return () => {
      clearTimeout(waitingTimer);
      unsubscribe();
    };
  }, [appReady, isAuthed, refreshFailedCount, refreshWaitingCount]);

  // The previous and next item on a media or collection item page
  const previousItem = isMediaPage ? previousMediaItem : isCollectionItemPage ? previousCollectionItem : null;
  const nextItem = isMediaPage ? nextMediaItem : isCollectionItemPage ? nextCollectionItem : null;
  const goToPrevious = () => {
    if (isMediaPage && previousMediaItem) {
      useMediaStore.setState({ mediaItem: previousMediaItem });
      // The download counts are hidden again on the next item
      useMediaPageStore.getState().setShowDownloadCounts(false);
    }
    if (isCollectionItemPage && previousCollectionItem)
      useCollectionStore.setState({ collectionItem: previousCollectionItem });
  };
  const goToNext = () => {
    if (isMediaPage && nextMediaItem) {
      useMediaStore.setState({ mediaItem: nextMediaItem });
      // The download counts are hidden again on the next item
      useMediaPageStore.getState().setShowDownloadCounts(false);
    }
    if (isCollectionItemPage && nextCollectionItem) useCollectionStore.setState({ collectionItem: nextCollectionItem });
  };

  // The left and right arrow keys go to the previous and next item, unless typing or a window is open
  const goToPreviousRef = useRef(goToPrevious);
  const goToNextRef = useRef(goToNext);
  goToPreviousRef.current = goToPrevious;
  goToNextRef.current = goToNext;
  useEffect(() => {
    if (!isMediaPage && !isCollectionItemPage) return;
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key !== "ArrowLeft" && e.key !== "ArrowRight") return;
      if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey || e.shiftKey) return;
      if (
        e.target instanceof Element &&
        e.target.closest("input, textarea, select, [contenteditable='true'], [role='slider']")
      )
        return;
      if (document.querySelector("[role='dialog'], [role='menu'], [role='listbox']")) return;
      if (e.key === "ArrowLeft") goToPreviousRef.current();
      else goToNextRef.current();
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [isMediaPage, isCollectionItemPage]);

  const handleNavLinkClick = (e: React.MouseEvent, href: string) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
    e.preventDefault();
    handleNavClick(href);
  };

  // Handle Logout
  const handleLogout = async () => {
    await Logout(); // clears the HttpOnly session cookie server-side
    await DeepResetAllStores();
    window.location.href = "/login";
  };

  type NavLink = {
    href: string;
    label: string;
    icon: LucideIcon;
    active: boolean;
    badge?: number; // Failed downloads
    waiting?: number; // Downloads waiting in the queue
  };

  // The main pages, shown in the bar on bigger screens and in the menu on smaller ones
  const navLinks: NavLink[] = [
    { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard, active: isDashboardPage },
    {
      href: "/media-items",
      label: "Media Items",
      icon: Clapperboard,
      active: isMediaItemsPage || isMediaPage,
    },
    { href: "/saved-sets", label: "Saved Sets", icon: BookmarkIcon, active: pathName.startsWith("/saved-sets") },
    ...(hasCollections
      ? [
          {
            href: "/collections",
            label: "Collections",
            icon: LayoutGrid,
            active: pathName.startsWith("/collections") || isCollectionItemPage,
          },
        ]
      : []),
    {
      href: "/download-queue",
      label: "Queue",
      icon: ListOrdered,
      active: pathName.startsWith("/download-queue"),
      badge: failedCount,
      waiting: waitingCount,
    },
    { href: "/statistics", label: "Statistics", icon: ChartColumn, active: pathName.startsWith("/statistics") },
  ];

  // The pages only in the menu
  const menuLinks: NavLink[] = [
    { href: "/settings", label: "Settings", icon: FileCogIcon, active: pathName.startsWith("/settings") },
    { href: "/logs", label: "Logs", icon: Logs, active: isLogsPage },
    { href: "/jobs", label: "Jobs", icon: Clock, active: pathName.startsWith("/jobs") },
  ];

  // The home page is first in the bar, or the menu on smaller screens, even when it's a menu page
  const homeLink = [...navLinks, ...menuLinks].find(({ href }) => href === homePage.href);
  const barLinks = homeLink ? [homeLink, ...navLinks.filter((link) => link !== homeLink)] : navLinks;

  const changeLogUpdateHref = `/change-log?currentVersion=${encodeURIComponent(version)}&updates=true&latestVersion=${encodeURIComponent(latestVersion ?? "")}`;

  return (
    <nav
      suppressHydrationWarning
      className="sticky top-0 z-50 flex h-(--navbar-height) items-center gap-2 border-b border-border/60 bg-background/75 px-4 backdrop-blur-xl sm:px-6"
    >
      {/* Left: Logo */}
      <button
        type="button"
        onClick={handleHomeClick}
        aria-label={`aura, go to ${homePage.label}`}
        className="relative shrink-0 cursor-pointer select-none transition-transform active:scale-95"
        style={{
          width: logoSrc === "/aura_logo.svg" ? "40px" : "120px",
          height: logoSrc === "/aura_logo.svg" ? "24px" : "28px",
        }}
      >
        <AuraLogo small={logoSrc === "/aura_logo.svg"} className="absolute inset-0 h-full w-full" />
      </button>

      {/* Search, beside the logo, only once set up and loaded */}
      <div className="relative mx-1 flex min-w-0 flex-1 sm:mx-2 lg:max-w-md">
        {appReady && !isLoginPage && !isOnboardingPage && (
          <div className="relative w-full">
            <DynamicSearch placeholder="Search" />
          </div>
        )}
      </div>

      {/* Right: the main pages, previous and next item, and the menu */}
      <div className="ml-auto flex shrink-0 items-center gap-1.5">
        {/* The main pages, with labels when there's room */}
        {appReady && isAuthed && !isLoginPage && !isOnboardingPage && (
          <div className="mr-1 hidden items-center gap-0.5 lg:flex">
            {barLinks.map(({ href, label, icon: Icon, active, badge, waiting }) => (
              <Link
                key={href}
                href={href}
                onClick={(e) => handleNavLinkClick(e, href)}
                aria-current={active ? "page" : undefined}
                aria-label={label}
                title={label}
                className={cn(
                  "relative inline-flex h-9 items-center gap-2 rounded-lg px-2.5 text-sm font-medium transition-colors",
                  active
                    ? "bg-primary/15 text-primary"
                    : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"
                )}
              >
                <Icon className="h-4 w-4" />
                <span className="hidden xl:inline">{label}</span>
                {!!waiting && (
                  <span
                    className="absolute -top-0.5 -left-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-primary px-1 text-[10px] font-bold text-primary-foreground tabular-nums"
                    title={`${waiting} waiting`}
                  >
                    {waiting}
                  </span>
                )}
                {!!badge && (
                  <span
                    className="absolute -top-0.5 -right-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-red-500 px-1 text-[10px] font-bold text-white tabular-nums"
                    title={`${badge} failed`}
                  >
                    {badge}
                  </span>
                )}
              </Link>
            ))}
          </div>
        )}
        {/* Hidden when there's no previous or next item */}
        {(previousItem || nextItem) && (
          <div className="flex items-center rounded-lg border border-border/60">
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 cursor-pointer rounded-r-none text-primary disabled:text-muted-foreground"
              disabled={!previousItem}
              onClick={goToPrevious}
              aria-label="Previous item"
              title="Previous item (←)"
            >
              <ChevronLeft className="h-5 w-5" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 cursor-pointer rounded-l-none border-l border-border/60 text-primary disabled:text-muted-foreground"
              disabled={!nextItem}
              onClick={goToNext}
              aria-label="Next item"
              title="Next item (→)"
            >
              <ChevronRight className="h-5 w-5" />
            </Button>
          </div>
        )}
        {isAuthed && !isLoginPage && menuHasItems && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                aria-label={
                  hasNewVersion
                    ? "Menu, a new version is available"
                    : failedCount > 0
                      ? `Menu, ${failedCount} failed downloads`
                      : "Menu"
                }
                className="relative h-9 w-9 cursor-pointer text-muted-foreground hover:text-foreground"
              >
                <MenuIcon className="h-5 w-5" />
                {/* Failed downloads, shown on the Queue link on bigger screens */}
                {appReady && failedCount > 0 && (
                  <span className="absolute top-1.5 right-1.5 h-2 w-2 rounded-full bg-red-500 ring-2 ring-background lg:hidden" />
                )}
                {hasNewVersion && (
                  <span className="absolute right-1.5 bottom-1.5 h-2 w-2 rounded-full bg-amber-400 ring-2 ring-background" />
                )}
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent className="w-56" side="bottom" align="end">
              {appReady && (
                <>
                  {/* The main pages are in the bar on bigger screens, the home page first */}
                  {barLinks.map(({ href, label, icon: Icon, badge, waiting }) => (
                    <DropdownMenuItem
                      key={href}
                      className="cursor-pointer lg:hidden"
                      onClick={() => handleNavClick(href)}
                    >
                      <Icon />
                      <span className="flex-1">{href === "/download-queue" ? "Download Queue" : label}</span>
                      {!!waiting && <span className="text-xs font-medium text-primary">{waiting} waiting</span>}
                      {!!badge && <span className="text-xs font-medium text-red-400">{badge} failed</span>}
                    </DropdownMenuItem>
                  ))}
                  {IS_DEV_BUILD && (
                    <DropdownMenuItem className="cursor-pointer" onClick={() => router.push("/sandbox")}>
                      <FlaskConical />
                      Test Sandbox
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuSeparator className="lg:hidden" />
                  {/* The home page is with the main pages */}
                  {menuLinks
                    .filter(({ href }) => href !== homePage.href)
                    .map(({ href, label, icon: Icon }) => (
                      <DropdownMenuItem key={href} className="cursor-pointer" onClick={() => router.push(href)}>
                        <Icon />
                        {label}
                      </DropdownMenuItem>
                    ))}
                  {isWideScreen && (
                    <>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem className="cursor-pointer" onSelect={(e) => e.preventDefault()}>
                        <ViewDensitySlider />
                      </DropdownMenuItem>
                    </>
                  )}
                </>
              )}
              {hasNewVersion && (
                <>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    className="cursor-pointer text-amber-400 focus:text-amber-300"
                    onClick={() => router.push(changeLogUpdateHref)}
                  >
                    <Sparkles className="text-amber-400" />
                    New version {latestVersion}
                  </DropdownMenuItem>
                </>
              )}
              {showLogout && (
                <>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem variant="destructive" className="cursor-pointer" onClick={handleLogout}>
                    <LogOutIcon />
                    Logout
                  </DropdownMenuItem>
                </>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
    </nav>
  );
}
