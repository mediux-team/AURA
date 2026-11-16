// Define the main API response structure
export interface APIResponse<T> {
  status: string; // 'success' | 'error' | 'warn'
  data?: T; // Optional response data
  error?: LogErrorInfo; // Optional error information
}

export interface LogData {
  status: string;
  level: string;
  message: string;
  name: string;
  timestamp: string;
  elapsed_us: number;
  route?: LogRouteInfo;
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
