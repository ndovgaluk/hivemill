// HM-160: the JSON of /api/fork/v1/tsr/goal (fork_tsr_live.go ForkTsrList, HM-158) and the panel's addresses.
export const TsrApi = {
  Goal: "/api/fork/v1/tsr/goal",
  Events: "/api/fork/v1/tsr/events", // HM-159: server-sent "changed" events
  Act: "/act/fork/tsr",
} as const;
export const TsrQuery = { Goal: "goal", Refresh: "refresh", RefreshOn: "1" } as const;
export const TsrField = { Goal: "goal", Key: "key", Action: "action", Back: "back" } as const;
export const TsrAction = { Link: "link", Unlink: "unlink" } as const;
export const TSR_CHANGED_EVENT = "changed";

export const TsrState = { Todo: "todo", Active: "active", Done: "done" } as const;
export type TsrState = (typeof TsrState)[keyof typeof TsrState];
export const TsrError = { None: "", NotConfigured: "not_configured", Unauthorized: "unauthorized", Unreachable: "unreachable" } as const;

/** fork_tsr.go forkTsrKeyRE: what the server accepts as a key. */
export const TSR_KEY_PATTERN = /^[A-Za-z0-9]+-[0-9]+$/;
/** The server reads at most this many linked keys (fork_tsr_live.go); more sets truncated. */
export const TSR_MAX_KEYS = 20;

export interface TsrRow {
  key: string;
  title: string;
  color: string;
  state: TsrState;
  in_review: boolean;
  status: string;
}

export interface TsrGroup {
  key: string; // "" for the linked keys without children
  title: string;
  type: string;
  color: string;
  missing?: boolean;
  rows: TsrRow[];
}

export interface TsrList {
  goal: string;
  web_url: string;
  error: string;
  as_of: string;
  version: number;
  truncated: boolean;
  live: boolean;
  groups: TsrGroup[];
}
