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
} as const;
