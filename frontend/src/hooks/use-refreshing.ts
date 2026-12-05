import { useEffect, useId, useState } from "react";

import { dismissRefreshToast, refreshToastShowing, showRefreshToast } from "@/components/shared/refresh-toast";

interface RefreshToastText {
  title: string; // Shown while refreshing
  doneTitle: string; // Shown once it's done
  errorTitle: string; // Shown when the refresh returns false
  detail?: string; // Shown under the bar, like where it loads from
}

// Runs a refresh, and says whether one is running. With toast text, its progress shows in a toast.
// The refresh returns false when it failed.
export function useRefreshing(
  refresh: () => Promise<unknown>,
  toastText?: RefreshToastText
): [boolean, () => Promise<void>] {
  const [refreshing, setRefreshing] = useState(false);
  const toastID = `refresh-${useId()}`;

  // Leaving the page takes the toast away, as it stops being updated
  useEffect(() => () => dismissRefreshToast(toastID), [toastID]);

  const run = async () => {
    setRefreshing(true);
    if (toastText) showRefreshToast(toastID, { status: "loading", title: toastText.title, detail: toastText.detail });
    let ok = false;
    try {
      ok = (await refresh()) !== false;
    } finally {
      setRefreshing(false);
      if (toastText && refreshToastShowing(toastID)) {
        showRefreshToast(toastID, {
          status: ok ? "success" : "error",
          title: ok ? toastText.doneTitle : toastText.errorTitle,
          detail: ok ? toastText.detail : "The error is shown on the page",
        });
      }
    }
  };
  return [refreshing, run];
}
