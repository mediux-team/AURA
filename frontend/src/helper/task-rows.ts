import type { BackgroundTask } from "@/types/tasks";

// What happened to each row of an item task, in order
export interface ItemTaskResult {
  label: string;
  status: "completed" | "failed" | "skipped";
  message?: string;
}

// taskRowStatus is where a row of a background task that works through its rows in order is up to
export const taskRowStatus = (
  task: BackgroundTask<ItemTaskResult[]>,
  index: number
): { status: "pending" | "in-progress" | "completed" | "failed" | "skipped"; error?: string } => {
  const result = task.result?.[index];
  if (!task.running && result) return { status: result.status, error: result.message };
  if (!task.running && task.error) return { status: "failed", error: task.error };
  if (index < task.done) return { status: "completed" };
  if (index === task.done && task.running) return { status: "in-progress" };
  return { status: "pending" };
};
