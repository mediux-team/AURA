import type { TYPE_SORT_ORDER_OPTIONS } from "@/types/ui-options";

// Sorts by how many times each set was downloaded on MediUX
export const compareDownloadCount = (
  countA: number | undefined,
  countB: number | undefined,
  order: TYPE_SORT_ORDER_OPTIONS
): number => {
  const a = countA ?? 0;
  const b = countB ?? 0;
  return order === "desc" ? b - a : a - b;
};
