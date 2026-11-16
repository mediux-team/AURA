import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";
import { subscribeToAppEvents } from "@/services/events";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";
import type { BackgroundTask } from "@/types/tasks";

// Subscribes to the background tasks. The running and recent tasks are sent first, then each change to a task.
// The tasks are sent again after the app's events stream reconnects, to catch up on what was missed.
export const subscribeToTasks = (
  onSnapshot: (tasks: BackgroundTask[]) => void,
  onTask: (task: BackgroundTask) => void
): (() => void) =>
  subscribeToAppEvents("tasks", (event) => {
    if (event.type === "snapshot") onSnapshot(event.tasks ?? []);
    else if (event.task) onTask(event.task);
  });

// One background task, null when aura doesn't know it, like after a restart
export const GetTask = async (id: string): Promise<APIResponse<{ task: BackgroundTask | null }>> => {
  try {
    const response = await apiClient.get<APIResponse<{ task: BackgroundTask | null }>>(`/tasks/${id}`);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error getting the task");
    }
    return response.data;
  } catch (error) {
    log(
      "ERROR",
      "API - Tasks",
      "Get Task",
      `Failed to get the task: ${error instanceof Error ? error.message : error}`
    );
    return ReturnErrorMessage<{ task: BackgroundTask | null }>(error);
  }
};
