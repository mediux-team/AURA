import { ReturnErrorMessage } from "@/services/api-error-return";

import { useCallback, useEffect, useRef, useState } from "react";

import type { APIResponse } from "@/types/api/api-response";

// A default that stays the same between renders
const alwaysHasPages = () => true;

// How many loaded pages are kept, with keepPages on
const maxKeptPages = 30;

// Loads a page for a query, only the newest request updates the page.
// With keepPages, loaded pages are kept and shown at once when asked for again, then checked for changes.
export function usePagedLoad<Q extends { page: number }, D extends { page: number }>(
  fetchPage: (q: Q, refresh: boolean) => Promise<APIResponse<D>>,
  errorMessage: string,
  setCurrentPage: (page: number) => void,
  hasPages: (q: Q) => boolean = alwaysHasPages,
  keepPages = false
) {
  const [shown, setShown] = useState<{ query: Q; data: D } | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<APIResponse<unknown> | null>(null);
  const [timing, setTiming] = useState<{ startedAt: number | null; finishedAt: number | null }>({
    startedAt: null,
    finishedAt: null,
  });
  const latestRequest = useRef(0);
  const kept = useRef(new Map<string, { data: D; json: string }>());
  // Pages loaded before a refresh aren't kept
  const keptGeneration = useRef(0);

  const keep = useCallback((key: string, data: D, json: string) => {
    kept.current.delete(key);
    kept.current.set(key, { data, json });
    if (kept.current.size > maxKeptPages) kept.current.delete(kept.current.keys().next().value!);
  }, []);

  const load = useCallback(
    async (q: Q, refresh = false) => {
      const startedAt = performance.now();
      const request = ++latestRequest.current;
      const key = JSON.stringify(q);
      if (refresh) {
        kept.current.clear();
        keptGeneration.current++;
      }
      const keptPage = keepPages ? kept.current.get(key) : undefined;
      if (keptPage) {
        setShown({ query: q, data: keptPage.data });
        setError(null);
        setLoading(false);
        setTiming({ startedAt, finishedAt: performance.now() });
      } else {
        setLoading(true);
      }
      const response = await fetchPage(q, refresh);
      if (request !== latestRequest.current) return;
      setLoading(false);
      if (response.status === "error" || !response.data) {
        if (!keptPage) setError(response.status === "error" ? response : ReturnErrorMessage<unknown>(errorMessage));
        return false;
      }

      if (keepPages) {
        const json = JSON.stringify(response.data);
        // Already shown and nothing changed
        if (keptPage?.json === json) return true;
        keep(key, response.data, json);
      }
      setShown({ query: q, data: response.data });
      setError(null);
      if (!keptPage) setTiming({ startedAt, finishedAt: performance.now() });

      // A page past the end shows the last page
      if (hasPages(q) && response.data.page !== q.page) setCurrentPage(response.data.page);
      return true;
    },
    [fetchPage, errorMessage, setCurrentPage, hasPages, keepPages, keep]
  );

  // Loads a page to keep, without showing it
  const prefetch = useCallback(
    async (q: Q) => {
      const key = JSON.stringify(q);
      if (!keepPages || kept.current.has(key)) return;
      const generation = keptGeneration.current;
      const response = await fetchPage(q, false);
      if (generation !== keptGeneration.current || response.status === "error" || !response.data) return;
      if (response.data.page !== q.page) return;
      keep(key, response.data, JSON.stringify(response.data));
    },
    [fetchPage, keepPages, keep]
  );

  return { shown, loading, error, setError, timing, load, prefetch };
}

// A new search starts at the first page
export function useFirstPageOnSearch(searchQuery: string, setCurrentPage: (page: number) => void) {
  const previousSearch = useRef(searchQuery);
  useEffect(() => {
    if (searchQuery !== previousSearch.current) {
      previousSearch.current = searchQuery;
      setCurrentPage(1);
    }
  }, [searchQuery, setCurrentPage]);
}
