import GlobalError from "@/app/error";

import { useRouteError } from "react-router";

// ErrorPage shows app/error.tsx when a page fails. Trying again loads the page again.
export function ErrorPage() {
  const error = useRouteError();
  const shown = error instanceof Error ? error : new Error(String(error ?? "Unknown error"));
  return <GlobalError error={shown} reset={() => window.location.reload()} />;
}
