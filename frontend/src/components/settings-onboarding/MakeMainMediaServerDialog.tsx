"use client";

import {
  PreviewMainMediaServerSwitch,
  SwitchMainMediaServer,
  type SwitchMainPlan,
} from "@/services/config/main-media-server";
import { Loader2, TriangleAlert } from "lucide-react";

import React, { useEffect, useState } from "react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Progress } from "@/components/ui/progress";

import { ClearAllStores } from "@/lib/stores/clear-all-stores";
import { useRunningTask, useTask, useTasksStore } from "@/lib/stores/global-store-tasks";

import type { AppConfigMediaServer } from "@/types/config/config";
import type { BackgroundTask } from "@/types/tasks";

interface MakeMainMediaServerDialogProps {
  server: AppConfigMediaServer | null; // The media server to make the main one. The dialog is open while it is set.
  onClose: () => void;
}

// What each step of the switch is doing
const switchStepText = (task: BackgroundTask) => {
  switch (task.step) {
    case "getting_items":
      return "Getting your saved items from the new main media server";
    case "moving_items":
      return "Moving your saved sets";
    case "reloading":
      return "Loading the new main media server's libraries";
    default:
      return "Checking your saved items";
  }
};

// Shows what happens to the saved items, then makes the media server the main one.
// The switch is a background task, so it finishes even if this window is closed or the connection drops.
export const MakeMainMediaServerDialog: React.FC<MakeMainMediaServerDialogProps> = ({ server, onClose }) => {
  const [plan, setPlan] = useState<SwitchMainPlan | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [taskID, setTaskID] = useState<string | null>(null);
  const [starting, setStarting] = useState(false);
  const name = server?.name || server?.type || "this media server";

  // The switch this window started, or one that is already running
  const runningSwitch = useRunningTask("main_media_server_switch");
  const startedSwitch = useTask(taskID);
  const task = startedSwitch ?? runningSwitch;
  const switching = starting || !!task?.running;

  // Check the saved items when the window opens, unless a switch is already running
  useEffect(() => {
    const serverID = server?.id;
    if (!serverID) return;
    let cancelled = false;
    setPlan(null);
    setError(null);
    setTaskID(null);
    void PreviewMainMediaServerSwitch(serverID).then((response) => {
      if (cancelled) return;
      if (response.status === "error" || !response.data) {
        setError(response.error?.message || "Could not check the saved items");
        return;
      }
      setPlan(response.data.plan);
    });
    return () => {
      cancelled = true;
    };
  }, [server?.id]);

  // Once the switch has finished, every item is different on the new main media server, so load everything again
  useEffect(() => {
    if (!startedSwitch || startedSwitch.running) return;
    if (startedSwitch.error) {
      setError(startedSwitch.error);
      return;
    }
    void ClearAllStores().then(() => window.location.reload());
  }, [startedSwitch]);

  const handleSwitch = async () => {
    if (!server?.id) return;
    setStarting(true);
    setError(null);
    const response = await SwitchMainMediaServer(server.id);
    setStarting(false);
    if (response.status === "error" || !response.data?.task) {
      setError(response.error?.message || "Could not change the main media server");
      return;
    }
    useTasksStore.getState().setTask(response.data.task);
    setTaskID(response.data.task.id);
  };

  const notFound = (plan?.items ?? []).filter((item) => !item.found);
  const total = plan?.items?.length ?? 0;
  const found = total - notFound.length;
  const libraryChanges = Object.entries(plan?.library_changes ?? {}).filter(([from, to]) => from !== to);

  return (
    <Dialog open={server !== null} onOpenChange={(open) => !open && !starting && onClose()}>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Make {name} the main media server?</DialogTitle>
          <DialogDescription>
            The Media Items page will show {name}'s items, and only {name} will save images locally. Your saved sets
            move to the same items on {name}.
          </DialogDescription>
        </DialogHeader>

        {!plan && !task?.running && !error && (
          <p className="flex items-center gap-2 text-sm text-muted-foreground">
            <Loader2 className="h-4 w-4 animate-spin" />
            Checking your saved items on {name}...
          </p>
        )}

        {/* The switch, while it runs on the server */}
        {task?.running && (
          <div className="space-y-2 text-sm">
            <p className="flex items-center gap-2 font-medium">
              <Loader2 className="h-4 w-4 animate-spin" />
              {switchStepText(task)}
              {task.step === "getting_items" && task.total > 0 && (
                <span className="ml-auto tabular-nums text-muted-foreground">
                  {task.done.toLocaleString()} of {task.total.toLocaleString()}
                </span>
              )}
            </p>
            {task.step === "getting_items" && task.total > 0 && <Progress value={(task.done / task.total) * 100} />}
            <p className="text-muted-foreground">
              This can take a few minutes. It keeps going if you close this window, and the page reloads when it&apos;s
              done.
            </p>
          </div>
        )}

        {plan && !task?.running && (
          <div className="space-y-3 text-sm">
            {plan.blocked && (
              <Alert className="border-amber-500 text-amber-500">
                <TriangleAlert className="h-4 w-4" />
                <AlertTitle>Can't switch right now</AlertTitle>
                <AlertDescription>{plan.blocked}</AlertDescription>
              </Alert>
            )}
            <ul className="list-disc space-y-1 pl-5">
              <li>
                {total === 0
                  ? "There are no saved items to move."
                  : found === total
                    ? `All ${total} saved ${total === 1 ? "item moves" : "items move"} to ${name}.`
                    : `${found} out of ${total} saved ${total === 1 ? "item moves" : "items move"} to ${name}.`}
              </li>
              {plan.merged > 0 && (
                <li>
                  {plan.merged} saved {plan.merged === 1 ? "item becomes" : "items become"} one item on {name}, e.g. two
                  editions of a movie. Their saved sets are kept.
                </li>
              )}
              {plan.not_found > 0 && (
                <li>
                  {plan.not_found} saved {plan.not_found === 1 ? "item isn't" : "items aren't"} on {name}. They are kept
                  and marked as not on the server.
                </li>
              )}
            </ul>

            {notFound.length > 0 && (
              <div className="rounded-md border p-3">
                <p className="mb-1 font-medium">Not on {name}</p>
                <ul className="space-y-0.5 text-muted-foreground">
                  {notFound.slice(0, 10).map((item) => (
                    <li key={`${item.tmdb_id}-${item.library_title}-${item.edition}`}>
                      {item.title} ({item.year}) - {item.library_title}
                    </li>
                  ))}
                  {notFound.length > 10 && <li>and {notFound.length - 10} more</li>}
                </ul>
              </div>
            )}

            {libraryChanges.length > 0 && (
              <div className="rounded-md border p-3">
                <p className="mb-1 font-medium">Libraries</p>
                <ul className="space-y-0.5 text-muted-foreground">
                  {libraryChanges.map(([from, to]) => (
                    <li key={from}>
                      {from} → {to}
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </div>
        )}

        {error && <p className="text-sm text-red-500">{error}</p>}

        <DialogFooter>
          <Button variant="ghost" onClick={onClose} disabled={starting} className="cursor-pointer">
            {task?.running ? "Close" : "Cancel"}
          </Button>
          <Button onClick={handleSwitch} disabled={!plan || !!plan.blocked || switching} className="cursor-pointer">
            {switching && <Loader2 className="h-4 w-4 animate-spin" />}
            {switching ? "Switching..." : "Make Main"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
};
