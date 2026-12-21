import type { Envelope } from "../../api.ts";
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
  task: () => structuredClone(task) as unknown as Envelope,
  taskHistory: () => structuredClone(taskHistory) as unknown as Envelope,
  taskAsks: () => structuredClone(taskAsks) as unknown as Envelope,
  taskForeign: () => structuredClone(taskForeign) as unknown as Envelope,
  session: () => structuredClone(session) as unknown as Envelope,
  sessionTools: () => structuredClone(sessionTools) as unknown as Envelope,
  sessionNofile: () => structuredClone(sessionNofile) as unknown as Envelope,
} as const;
