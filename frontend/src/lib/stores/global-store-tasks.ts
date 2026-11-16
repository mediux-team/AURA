import { create } from "zustand";

import type { BackgroundTask } from "@/types/tasks";

// The background tasks, kept up to date by the BackgroundTasks listener in the layout
interface TasksStore {
  tasks: Record<string, BackgroundTask>;
  setTasks: (tasks: BackgroundTask[]) => void;
  setTask: (task: BackgroundTask) => void;
}

export const useTasksStore = create<TasksStore>()((set) => ({
  tasks: {},
  setTasks: (tasks) => set({ tasks: Object.fromEntries(tasks.map((task) => [task.id, task])) }),
  setTask: (task) => set((state) => ({ tasks: { ...state.tasks, [task.id]: task } })),
}));

// useTask follows one background task, undefined until the tasks stream has sent it
export const useTask = (id: string | null | undefined) => useTasksStore((state) => (id ? state.tasks[id] : undefined));

// useRunningTask is the running task of a kind, if there is one
export const useRunningTask = (kind: BackgroundTask["kind"]) =>
  useTasksStore((state) => Object.values(state.tasks).find((task) => task.kind === kind && task.running));
