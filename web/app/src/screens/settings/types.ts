import type { RoleName } from "../../constants.ts";
/** Upstream's settings page model (consoleView and its page views, untagged, so Go field names) and derived.settings. */

export const SettingsKind = { Settings: "settings" } as const;
export const SETTINGS_PAGE = "Console";
export const SETTINGS_DERIVED = "settings";
export const PFILTER = "PFilter";
/** set-skills form: the skills page searches itself (GET, no context but SettingsContext). */
export const SKILLS_ACTION = "/settings/skills";

/** consoleView.Tab: the page a /settings route shows. */
export const SetTab = {
  Limits: "limits",
  Projects: "projects",
  Agents: "agents",
  Models: "models",
  Review: "review",
  Machines: "machines",
  Skills: "skills",
  Mcp: "mcp",
  Search: "search",
  Audit: "audit",
  Guardrails: "guardrails",
  Keys: "keys",
  Notifications: "notifications",
  Fork: "fork",
  Files: "files",
  Builtin: "builtin",
  Users: "users", // HM-183
} as const;
export type SetTabName = (typeof SetTab)[keyof typeof SetTab];

/** derived.settings.actions keys (fork_derived_settings.go forkSetAct*). */
export const SetAction = {
  Limits: "limits",
  Projects: "projects",
  Agents: "agents",
  Session: "agents_session",
  Review: "review",
  Machines: "machines",
  Guardrails: "guardrails",
  Keys: "keys",
  Notifications: "notifications",
  Logout: "logout",
  Fork: "fork",
  Set: "set",
  Reset: "reset",
  FileSet: "file_set",
  FileReset: "file_reset",
  Users: "users", // HM-181
  Account: "account", // HM-181
} as const;
export type SetActionName = (typeof SetAction)[keyof typeof SetAction];

/** derived.settings.links keys. */
export const SetLink = { Usage: "usage", Agents: "agents", Tasks: "tasks", Skills: "skills" } as const;

/** Upstream's value-source words that settings_*.html compare against. */
export const Src = { Default: "default", Config: "config", Ok: "ok", On: "on", Off: "off", Verified: "verified", Dollar: "$", Seconds: "s", Boss: "boss" } as const;

export interface HiddenField {
  K: string;
  V: string;
}
export interface SetSrc {
  Word: string;
  Title: string;
}

export interface ConsoleRow {
  Key: string;
  Name: string;
  Help: string;
  Unit: string;
  Value: string;
  Shown: string;
  Default: string;
  Reserved: boolean;
  Secret: boolean;
  Changed: boolean;
  Why: string;
  Err: string;
  EditorLink: string;
  EditorLabel: string;
}
export interface ConsoleGroup {
  ID: string;
  Name: string;
  Reserved: boolean;
  Rows: ConsoleRow[];
}
export interface ConsoleProject {
  ID: string;
  On: boolean;
  Registered: boolean;
}
export interface ConsoleChange {
  When: string;
  What: string;
  Old: string;
  New: string;
  IP: string;
  Secret: boolean;
}

/** setRow (settings_agents.html "setrow"): agents and review rows. */
export interface SetRow {
  Key: string;
  Name: string;
  Help: string;
  Value: string;
  Shown: string;
  Src: string;
  Options: string[] | null;
  Edit: boolean;
  Confirm: boolean;
  Link: string;
  LinkText: string;
  Cmd: string;
  Err: string;
}

export interface AgentRole {
  ID: string;
  Name: string;
  Purpose: string;
  Session: boolean;
  On: boolean;
  Term: string;
  Boss: { Text: string; Tone: string; Reason: string } | null;
  Rows: SetRow[] | null;
  Edit: boolean;
  Conc: string;
  ConcHelp: string;
  ConcSrc: string;
  Prompt: string;
  PromptSrc: string;
  PromptHead: string;
  PromptShown: number;
  PromptLines: number;
  Template: string;
  TplSrc: string;
  Allowed: string;
  Allow: number;
  Deny: number;
}
export interface AgentsView {
  Roles: AgentRole[];
  Err: string;
}

export interface ModelRow {
  Name: string;
  Roles: { Name: string; Href: string }[] | null;
  Allowed: boolean;
  Efforts: string;
  Rates: string[] | null;
  Fast: string;
}
export interface ModelsView {
  Rows: ModelRow[];
  Week: string;
  PricesAsOf: string;
  SpendURL: string;
  Sessions: number;
}

export interface ReviewView {
  Rounds: SetRow[];
  RoundsEdit: boolean;
  Judge: SetRow[];
  Merge: SetRow[];
  MergeEdit: boolean;
  Timing: SetRow[];
  TimingEdit: boolean;
  Tiers: { Tier: string; What: string; Merges: string }[];
  Limits: { ID: string; What: string }[];
  Rules: { Project: string; From: string; Src: string; Err: string; Small: number; Large: number; Sensitive: number }[];
  JudgePrompt: string;
  JudgeSrc: string;
  Lessons: { ID: string; Title: string; Status: string }[] | null;
  LessonsErr: string;
  MaxTier: string;
}

export interface MachRow {
  Key: string;
  Name: string;
  Help: string;
  Value: string;
  Unit: string;
  Src: SetSrc;
  Err: string;
}
export interface MachCard {
  ID: string;
  Name: string;
  Title: string;
  Mode: string;
  ModeHelp: string;
  ModeSrc: SetSrc;
  Facts: { Name: string; Value: string; Tone: string }[] | null;
  Label: MachRow | null;
  Listed: boolean;
  Order: number;
  Coordinator: boolean;
  State: string;
  Tone: string;
  Running: number;
  LastSeen: string;
  CanList: boolean;
  CanUnlist: boolean;
}
export interface PeerRole {
  Word: string;
  Tone: string;
}
export interface MachPeer {
  ID: string;
  Name: string;
  Stale: string;
  Tasks: { Task: string; State: string }[] | null;
  Planner: PeerRole;
  Boss: PeerRole;
  Pulled: string;
}
export interface MachinesView {
  Solo: boolean;
  NoReading: string;
  Cap: MachRow[];
  Machines: MachCard[];
  Peers: MachPeer[] | null;
  Placement: boolean;
  List: string;
  AddCmd: string;
  ListCmd: string;
}

export interface Plugin {
  Name: string;
  Version: string;
  Skills: number;
  Where: string;
  Description: string;
}
export interface Skill {
  Name: string;
  Description: string;
  DescriptionMore: string;
  Author: string;
  Repo: string;
  Commit: string;
  Short: string;
  License: string;
  LicSrc: SetSrc;
  Roles: string;
  UseWhen: string;
  State: string;
  Tone: string;
  Why: string;
  Install: string;
  Unlink: string;
}
export interface SkillsView {
  Src: SetSrc;
  Query: string;
  Total: number;
  Skills: Skill[] | null;
  Missing: number;
  RolePlugins: Plugin[] | null;
  KitPlugins: Plugin[] | null;
  NoRepo: boolean;
}

export interface McpView {
  Roles: { Role: string; Template: string; Src: SetSrc; Connectors: string; Err: string }[];
  Servers: { Name: string; Transport: string; Target: string; From: string; Src: SetSrc; Roles: string[] | null; State: string; Tone: string }[] | null;
  Strict: string;
}

export interface GuardRuleGroup {
  ID: string;
  Name: string;
  Why: string;
  Rules: { Rule: string; Roles: string; Added: boolean }[];
}
export interface GuardStop {
  Key: string;
  Name: string;
  Help: string;
  Value: string;
  Unit: string;
  Input: string;
  Entered: string;
  Btn: string;
  Lower: boolean;
  Source: string;
  Err: string;
}
export interface GuardView {
  Roles: { Name: string; Role: string; Mode: string; DefaultMode: string }[];
  Deny: GuardRuleGroup[] | null;
  Allow: GuardRuleGroup[] | null;
  DenyN: number;
  AllowN: number;
  Overlay: string[] | null;
  OverlayPath: string;
  Entered: string;
  RuleErr: string;
  TemplateErr: string;
  OverlayErr: string;
  Checks: { K: string; V: string; Note: string }[] | null;
  Protected: string[] | null;
  ExportState: string;
  ExportLine: string;
  Export: { K: string; V: string; Note: string }[] | null;
  Network: string;
  Stops: GuardStop[] | null;
  HaltPct: number;
}

export interface SecretRow {
  Name: string;
  Use: string;
  Set: boolean;
  Source: string;
  Changed: string;
}
export interface KeysView {
  Factory: SecretRow[] | null;
  IOS: string[] | null;
  Env: SecretRow[] | null;
  StoreWhere: string;
  Readers: string;
  StoreErr: string;
  Stored: SecretRow[] | null;
  Name: string;
  NameErr: string;
  ValueErr: string;
}

export interface NotifyRow {
  Key: string;
  Name: string;
  Help: string;
  Unit: string;
  Value: string;
  Source: string;
  Err: string;
}
export interface NotifyView {
  AlertCmd: boolean;
  AlertSource: string;
  Ntfy: boolean;
  NtfyChanged: string;
  Delivery: string;
  Events: [string, string][] | null;
  Rows: NotifyRow[] | null;
  Digest: string;
  DigestFrom: string;
  Repos: { Project: string; Repo: string }[] | null;
}

export interface SettingsExt {
  Flash: string;
  FlashBad: boolean;
  Err: string;
  Guard: GuardView | null;
  Keys: KeysView | null;
  Notify: NotifyView | null;
}

export interface SearchView {
  Query: string;
  TooLong: boolean;
  Total: number;
  Hits: { Page: string; Href: string; Section: string; Key: string; Label: string; Help: string }[] | null;
}

export interface ConsoleView {
  Tab: string;
  Signed: boolean;
  Saved: string;
  Errs: ConsoleRow[] | null;
  Groups: ConsoleGroup[] | null;
  Projects: ConsoleProject[] | null;
  Changes: ConsoleChange[] | null;
  Agents: AgentsView | null;
  Models: ModelsView | null;
  Review: ReviewView | null;
  Machines: MachinesView | null;
  Skills: SkillsView | null;
  MCP: McpView | null;
  Ext: SettingsExt | null;
  Search: SearchView | null;
  Fork?: ForkPage | null;
  Files?: FilesPage | null;
  Builtin?: BuiltinPage | null;
  Users?: UsersView | null;
}

/** consoleView.Users (fork_auth_users.go forkUsersPage): the users page, super admin only. */
export interface UserRow {
  name: string;
  role: RoleName;
  disabled: boolean;
  locked: boolean;
  created: string;
  self: boolean;
  last_super: boolean;
}
export interface UsersView {
  rows: UserRow[];
  roles: { id: RoleName; label: string }[];
  rules: string[];
}

/** Built-in setting kinds (fork_settings_builtin.go BI*). */
export const BuiltinKind = { Int: "int", Float: "float", Choice: "choice", Text: "text", Prices: "prices", List: "list" } as const;

/** The separator of a list value's entries (fork_settings_builtin.go BIListSep). */
export const BUILTIN_LIST_SEP = "\n";

/** A pinned tool version shown on the Built-in tab (install.PinnedTool). */
export interface PinnedTool {
  name: string;
  version: string;
}
export type BuiltinKindName = (typeof BuiltinKind)[keyof typeof BuiltinKind];

/** The Built-in groups (fork_settings_builtin.go BIGroups). */
export const BuiltinGroup = { Limits: "limits", Timing: "timing", Capacity: "capacity", Money: "money", Models: "models", UI: "ui", Paths: "paths", Other: "other" } as const;

/** The five prices of one model in model_prices (fork_settings_builtin.go priceRowJSON). */
export const PriceField = { Input: "input", Output: "output", CacheRead: "cache_read", CacheWrite5m: "cache_write_5m", CacheWrite1h: "cache_write_1h" } as const;
export type PriceFieldName = (typeof PriceField)[keyof typeof PriceField];

/** consoleView.Builtin rows (forkBuiltinRow). */
export interface BuiltinRow {
  key: string;
  label: string;
  help: string;
  kind: BuiltinKindName;
  value: string;
  default: string;
  changed: boolean;
  options: string[] | null;
  min: number;
  max: number;
}

/** consoleView.Builtin (forkBuiltinPage): the rows by group. */
export interface BuiltinPage {
  groups: { name: string; rows: BuiltinRow[] }[];
  pinned: PinnedTool[] | null;
  flash: string;
}

/** forkFileRow kinds (fork_settings_files.go forkFile*). */
export const FileKind = { Text: "text", Secret: "secret", Choice: "choice", Link: "link" } as const;
/** forkFileNotSet: the shown word of an empty setting. */
export const FILE_NOT_SET = "not set";
export type FileKindName = (typeof FileKind)[keyof typeof FileKind];

/** consoleView.Files rows (fork_settings_files.go forkFileRow): one setting kept in a file, the config table or the environment. */
export interface FileRow {
  key: string;
  label: string;
  help: string;
  where: string;
  kind: FileKindName;
  value: string;
  shown: string;
  changed: boolean;
  options: string[] | null;
  link: string;
  env_note: string;
}

/** consoleView.Files (forkFilesPage). */
export interface FilesPage {
  rows: FileRow[];
  flash: string;
}

/** One entry of the settings index (forkSetHit): page path, anchor on it, key ("" for a section), lower-case text. */
export interface SetHit {
  path: string;
  anchor: string;
  key: string;
  text: string;
}

export interface SettingsDerived {
  tabs: { id: string; label: string; href: string; current: boolean }[];
  tab_label: string;
  context: HiddenField[];
  search_action: string;
  actions: Record<SetActionName, string>;
  links: Record<(typeof SetLink)[keyof typeof SetLink], string>;
  editor_hrefs: string[][];
  hit_hrefs: string[];
  index: SetHit[];
  models: { tokens: string; cost: string; role_hrefs: string[] }[];
  mcp: { env: string; headers: string; args: string }[];
}

/** Form field names of upstream's settings forms (settings*.html name=...). */
export const SetField = { Op: "op", Group: "group", Role: "role", Who: "who", Id: "id", Name: "name", Key: "key", Value: "value", Rule: "rule", Label: "label", Query: "q" } as const;

/** consoleView.Fork (fork_settings.go forkSettingsPage): the fork's own settings. */
export const ForkKind = { Switch: "switch", Int: "int", Choice: "choice", Url: "url", List: "list", Key: "key" } as const;
export const FORK_SWITCH_ON = "1";
export const FORK_SWITCH_OFF = "0";
export const ForkField = { Key: "key", Value: "value" } as const;
/** The fork settings page and the two console settings the sidebar saves itself (fork_settings_console.go, HM-155). */
export const FORK_SETTINGS_PATH = "/settings/fork";
export const FORK_SIDEBAR_WIDTH_KEY = "fork_sidebar_width";

export interface ForkOption {
  value: string;
  label: string;
}

export interface ForkRow {
  key: string;
  group: string;
  label: string;
  help: string;
  kind: string;
  options: ForkOption[] | null;
  min: number;
  max: number;
  default: string;
  danger: boolean;
  allow_empty: boolean;
  value: string;
  changed: boolean;
  err: string;
  entered: string;
  cmd: string;
}

export interface ForkGroup {
  name: string;
  help: string;
  rows: ForkRow[] | null;
}

export interface ForkReplaced {
  key: string;
  label: string;
  now: string;
}

/** The merge gate per project (fork_project_gate.go): projects.ci_gate, "" follows the factory value. */
export const CIGate = { Follow: "", PR: "pr", Local: "none" } as const;
export type CIGateName = (typeof CIGate)[keyof typeof CIGate];
export const ProjectGateField = { Project: "project", Mode: "mode" } as const;

export interface ForkProjectGates {
  factory: string;
  rows: { project: string; name: string; mode: CIGateName }[] | null;
  action: string;
}

export interface ForkPage {
  project_gates?: ForkProjectGates | null;
  signed: boolean;
  groups: ForkGroup[] | null;
  replaced: ForkReplaced[] | null;
  flash: string;
  replaced_title: string;
}
