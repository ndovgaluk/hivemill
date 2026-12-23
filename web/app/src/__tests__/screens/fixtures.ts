import type { Envelope } from "../../api.ts";
import home from "../../fixtures/home.json";
import homeAct from "../../fixtures/home-act.json";
import homeResults from "../../fixtures/home-results.json";
import board from "../../fixtures/board.json";
import boardAll from "../../fixtures/board-all.json";
import boardPanel from "../../fixtures/board-panel.json";
import machines from "../../fixtures/machines.json";
import limits from "../../fixtures/limits.json";
import hub from "../../fixtures/hub.json";
import flow from "../../fixtures/flow.json";
import flowTiming from "../../fixtures/flow-timing.json";
import quality from "../../fixtures/quality.json";
import spend from "../../fixtures/spend.json";
import spendTask from "../../fixtures/spend-task.json";
import changelog from "../../fixtures/changelog.json";
import changelogGoal from "../../fixtures/changelog-goal.json";
import goal from "../../fixtures/goal.json";
import goals from "../../fixtures/goals.json";
import project from "../../fixtures/project.json";
import settingsAgents from "../../fixtures/settings-agents.json";
import settingsAgentsOut from "../../fixtures/settings-agents-out.json";
import settingsAudit from "../../fixtures/settings-audit.json";
import settingsGuardrails from "../../fixtures/settings-guardrails.json";
import settingsFork from "../../fixtures/settings-fork.json";
import settingsForkOut from "../../fixtures/settings-fork-out.json";
import settingsFiles from "../../fixtures/settings-files.json";
import settingsBuiltin from "../../fixtures/settings-builtin.json";
import settingsKeys from "../../fixtures/settings-keys.json";
import settingsUsers from "../../fixtures/settings-users.json";
import settingsKeysOut from "../../fixtures/settings-keys-out.json";
import settingsLimits from "../../fixtures/settings-limits.json";
import settingsLimitsOut from "../../fixtures/settings-limits-out.json";
import settingsMachines from "../../fixtures/settings-machines.json";
import settingsMcp from "../../fixtures/settings-mcp.json";
import settingsModels from "../../fixtures/settings-models.json";
import settingsNotifications from "../../fixtures/settings-notifications.json";
import settingsProjects from "../../fixtures/settings-projects.json";
import settingsReview from "../../fixtures/settings-review.json";
import settingsSearch from "../../fixtures/settings-search.json";
import settingsSearchQ from "../../fixtures/settings-search-q.json";
import settingsSkills from "../../fixtures/settings-skills.json";
import settingsAuditOut from "../../fixtures/settings-audit-out.json";
import settingsGuardrailsOut from "../../fixtures/settings-guardrails-out.json";
import settingsMachinesOut from "../../fixtures/settings-machines-out.json";
import settingsMcpOut from "../../fixtures/settings-mcp-out.json";
import settingsModelsOut from "../../fixtures/settings-models-out.json";
import settingsNotificationsOut from "../../fixtures/settings-notifications-out.json";
import settingsProjectsOut from "../../fixtures/settings-projects-out.json";
import settingsReviewOut from "../../fixtures/settings-review-out.json";
import settingsSearchOut from "../../fixtures/settings-search-out.json";
import settingsSkillsOut from "../../fixtures/settings-skills-out.json";
import sessionNofile from "../../fixtures/session-nofile.json";
import sessionTools from "../../fixtures/session-tools.json";
import session from "../../fixtures/session.json";
import taskAsks from "../../fixtures/task-asks.json";
import taskForeign from "../../fixtures/task-foreign.json";
import taskHistory from "../../fixtures/task-history.json";
import task from "../../fixtures/task.json";
import tasks from "../../fixtures/tasks.json";

/** The server's envelopes (go/internal/hm/fork_screen_fixtures_test.go), a fresh copy per call so a test may change one. */
export const Fixture = {
  tasks: () => structuredClone(tasks) as unknown as Envelope,
  goals: () => structuredClone(goals) as unknown as Envelope,
  goal: () => structuredClone(goal) as unknown as Envelope,
  project: () => structuredClone(project) as unknown as Envelope,
  home: () => structuredClone(home) as unknown as Envelope,
  homeAct: () => structuredClone(homeAct) as unknown as Envelope,
  homeResults: () => structuredClone(homeResults) as unknown as Envelope,
  board: () => structuredClone(board) as unknown as Envelope,
  boardAll: () => structuredClone(boardAll) as unknown as Envelope,
  boardPanel: () => structuredClone(boardPanel) as unknown as Envelope,
  machines: () => structuredClone(machines) as unknown as Envelope,
  limits: () => structuredClone(limits) as unknown as Envelope,
  hub: () => structuredClone(hub) as unknown as Envelope,
  flow: () => structuredClone(flow) as unknown as Envelope,
  flowTiming: () => structuredClone(flowTiming) as unknown as Envelope,
  quality: () => structuredClone(quality) as unknown as Envelope,
  spend: () => structuredClone(spend) as unknown as Envelope,
  spendTask: () => structuredClone(spendTask) as unknown as Envelope,
  changelog: () => structuredClone(changelog) as unknown as Envelope,
  changelogGoal: () => structuredClone(changelogGoal) as unknown as Envelope,
  task: () => structuredClone(task) as unknown as Envelope,
  taskHistory: () => structuredClone(taskHistory) as unknown as Envelope,
  taskAsks: () => structuredClone(taskAsks) as unknown as Envelope,
  taskForeign: () => structuredClone(taskForeign) as unknown as Envelope,
  session: () => structuredClone(session) as unknown as Envelope,
  sessionTools: () => structuredClone(sessionTools) as unknown as Envelope,
  sessionNofile: () => structuredClone(sessionNofile) as unknown as Envelope,
  settingsAgents: () => structuredClone(settingsAgents) as unknown as Envelope,
  settingsAgentsOut: () => structuredClone(settingsAgentsOut) as unknown as Envelope,
  settingsAudit: () => structuredClone(settingsAudit) as unknown as Envelope,
  settingsGuardrails: () => structuredClone(settingsGuardrails) as unknown as Envelope,
  settingsFork: () => structuredClone(settingsFork) as unknown as Envelope,
  settingsForkOut: () => structuredClone(settingsForkOut) as unknown as Envelope,
  settingsFiles: () => structuredClone(settingsFiles) as unknown as Envelope,
  settingsBuiltin: () => structuredClone(settingsBuiltin) as unknown as Envelope,
  settingsKeys: () => structuredClone(settingsKeys) as unknown as Envelope,
  settingsUsers: () => structuredClone(settingsUsers) as unknown as Envelope,
  settingsKeysOut: () => structuredClone(settingsKeysOut) as unknown as Envelope,
  settingsLimits: () => structuredClone(settingsLimits) as unknown as Envelope,
  settingsLimitsOut: () => structuredClone(settingsLimitsOut) as unknown as Envelope,
  settingsMachines: () => structuredClone(settingsMachines) as unknown as Envelope,
  settingsMcp: () => structuredClone(settingsMcp) as unknown as Envelope,
  settingsModels: () => structuredClone(settingsModels) as unknown as Envelope,
  settingsNotifications: () => structuredClone(settingsNotifications) as unknown as Envelope,
  settingsProjects: () => structuredClone(settingsProjects) as unknown as Envelope,
  settingsReview: () => structuredClone(settingsReview) as unknown as Envelope,
  settingsSearch: () => structuredClone(settingsSearch) as unknown as Envelope,
  settingsSearchQ: () => structuredClone(settingsSearchQ) as unknown as Envelope,
  settingsSkills: () => structuredClone(settingsSkills) as unknown as Envelope,
  settingsAuditOut: () => structuredClone(settingsAuditOut) as unknown as Envelope,
  settingsGuardrailsOut: () => structuredClone(settingsGuardrailsOut) as unknown as Envelope,
  settingsMachinesOut: () => structuredClone(settingsMachinesOut) as unknown as Envelope,
  settingsMcpOut: () => structuredClone(settingsMcpOut) as unknown as Envelope,
  settingsModelsOut: () => structuredClone(settingsModelsOut) as unknown as Envelope,
  settingsNotificationsOut: () => structuredClone(settingsNotificationsOut) as unknown as Envelope,
  settingsProjectsOut: () => structuredClone(settingsProjectsOut) as unknown as Envelope,
  settingsReviewOut: () => structuredClone(settingsReviewOut) as unknown as Envelope,
  settingsSearchOut: () => structuredClone(settingsSearchOut) as unknown as Envelope,
  settingsSkillsOut: () => structuredClone(settingsSkillsOut) as unknown as Envelope,
} as const;
