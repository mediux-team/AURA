import apiClient from "@/services/api-client";
import { ReturnErrorMessage } from "@/services/api-error-return";

import { log } from "@/lib/logger";

import type { APIResponse } from "@/types/api/api-response";

export type JobInfo = {
  id: string;
  spec: string;
  enabled: boolean;
  next_run: string;
  prev_run: string;
  job_name: string;
  description: string;
  log_name?: string; // The name of its step in the logs
  running?: boolean; // Whether it's running now
  running_since?: string; // When the run going now started
  last_run?: JobRun; // How the last run since aura started went
  schedules?: JobSchedule[]; // The only schedules it can have, any cron when not set
};

// JobSchedule is a schedule a job can be set to
export type JobSchedule = {
  label: string;
  cron: string;
};

// JobRun is how a job's last run went
export type JobRun = {
  started_at: string;
  finished_at: string;
  error?: string; // Why the job failed
  problems?: number; // How many of its steps had an error, when it still finished
};

export interface GetAllJobs_Response {
  jobs: JobInfo[];
}

export const GetAllJobs = async (): Promise<APIResponse<GetAllJobs_Response>> => {
  log("INFO", "API - Jobs", "Fetch", "Fetching scheduled jobs");

  try {
    const response = await apiClient.get<APIResponse<GetAllJobs_Response>>(`/jobs`);
    if (response.data.status === "error") {
      throw new Error(response.data.error?.message || "Unknown error fetching jobs");
    }
    log("INFO", "API - Jobs", "Fetch", `Fetched scheduled jobs successfully`);
    return response.data;
  } catch (error) {
    log(
      "ERROR",
      "API - Jobs",
      "Fetch",
      `Fetching jobs failed: ${error instanceof Error ? error.message : "Unknown error"}`,
      error
    );
    return ReturnErrorMessage<GetAllJobs_Response>(error);
  }
};
