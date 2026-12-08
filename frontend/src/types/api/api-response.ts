// Define the main API response structure
export interface APIResponse<T> {
  status: string; // 'success' | 'error' | 'warn'
  data?: T; // Optional response data
  error?: LogErrorInfo; // Optional error information
}

export interface LogData {
  status: string;
  run_id?: string; // Tells this run apart from others with the same name
  parent_run_id?: string; // The run this one is an item of, like a job's run
  parent_run?: string; // The name of the run this one is an item of
  level: string;
  message: string;
  name: string;
  timestamp: string;
  elapsed_us: number;
  route?: LogRouteInfo;
  items?: Record<string, number>; // How the run's item runs went, by status
  actions?: LogAction[];
  time: string;
}

// A log entry that was just written, sent over the app's events stream for the Logs page
export interface WrittenLogEntry {
  timestamp: string;
  message: string;
  status: "success" | "warn" | "error"; // From the entry and its steps
  method?: string; // Empty for a background task
  path?: string;
  page_load: boolean; // A request that only loaded data and went fine
}

export interface LogStreamEvent {
  type: "entry";
  entry: WrittenLogEntry;
}

export interface LogRouteInfo {
  method: string;
  path: string;
  params: Record<string, string>;
  ip: string;
  response_bytes: number;
  action?: string; // The route's key in the Logs page actions, which matches routes with {params} too
}

export interface LogAction {
  name: string;
  kind?: string; // "event" for something that happened, empty for a step
  outcome?: string; // What the step did, in a few words
  status: string;
  level?: string;
  warnings?: Record<string, unknown>;
  result?: Record<string, unknown>;
  error?: LogErrorInfo;
  timestamp: string;
  elapsed_us: number;
  sub_actions?: LogAction[];
}

// Define the error structure
export interface LogErrorInfo {
  function: string;
  line_number: number;
  message: string;
  detail?: Record<string, unknown>;
  help?: string;
}
