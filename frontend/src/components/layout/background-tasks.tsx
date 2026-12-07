"use client";

import { subscribeToTasks } from "@/services/tasks";
import { toast } from "sonner";

import { useEffect } from "react";

import { useTasksStore } from "@/lib/stores/global-store-tasks";

import type { BackgroundTask } from "@/types/tasks";

// The kinds of tasks with no window of their own, so their progress shows in a notification
const PROGRESS_TOAST_KINDS: BackgroundTask["kind"][] = ["saved_sets_bulk", "retry_all_failed"];

// The kinds of tasks that run after each download, so only an error is notified
const QUIET_KINDS: BackgroundTask["kind"][] = ["silo_plugin_refresh"];

// The text of a task's progress, like "Redownload 12 saved sets: 4 of 12"
const progressText = (task: BackgroundTask) =>
  task.total > 0 ? `${task.title}: ${task.done.toLocaleString()} of ${task.total.toLocaleString()}` : task.title;

// Tells you when a background task finishes, wherever you are in the app, and keeps the tasks store up to date
export function BackgroundTasks() {
  useEffect(() => {
    const { setTasks, setTask } = useTasksStore.getState();
    // Only tasks seen running are notified, not ones that finished before this page opened
    const seenRunning = new Set<string>();
    const notified = new Set<string>();

    const onTask = (task: BackgroundTask) => {
      setTask(task);
      if (task.running) {
        seenRunning.add(task.id);
        if (PROGRESS_TOAST_KINDS.includes(task.kind)) {
          toast.loading(progressText(task), { id: task.id, description: task.current, duration: Infinity });
        }
        return;
      }
      if (!seenRunning.has(task.id) || notified.has(task.id)) return;
      notified.add(task.id);

      const options = { id: task.id, duration: 8000, description: undefined as string | undefined };
      if (task.error) {
        toast.error(`${task.title} didn't finish`, { ...options, description: task.error });
      } else if (task.failed > 0) {
        toast.warning(`${task.title} finished, ${task.failed} couldn't be done`, {
          ...options,
          description: task.errors.slice(0, 3).join("\n"),
        });
      } else if (!QUIET_KINDS.includes(task.kind)) {
        toast.success(`${task.title} finished`, options);
      }
    };

    // A task that finished while the page was hidden is notified when it shows again
    return subscribeToTasks((tasks) => {
      setTasks(tasks);
      for (const task of tasks) onTask(task);
    }, onTask);
  }, []);

  return null;
}
