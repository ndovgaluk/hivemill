import { render, screen, within } from "@testing-library/react";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

import { StateBadge } from "../components/pieces.tsx";
import { STATE_TONE, Tone, stateTone } from "../components/text.ts";
import { screens } from "../screens/registry.ts";
import { TaskKind } from "../screens/task/types.ts";
import { WorkText } from "../screens/work/text.ts";
import { WorkKind } from "../screens/work/types.ts";
import { Fixture } from "./screens/fixtures.ts";

// HM-169: every state is a coloured badge from one table. Vitest runs from web/app.
const BADGE = "state-badge";
const TONE_MARK: Record<string, string> = {
  [Tone.Info]: "sky-", [Tone.Ok]: "green-", [Tone.Warn]: "amber-", [Tone.Bad]: "red-", [Tone.Muted]: "bg-muted", [Tone.You]: "bg-primary",
};

describe("STATE_TONE", () => {
  it.each([
    ["Active", Tone.Info], ["running", Tone.Info], ["DONE", Tone.Ok], ["merged", Tone.Ok], ["queued", Tone.Warn],
    ["Waiting", Tone.Warn], ["failed", Tone.Bad], ["blocked", Tone.Bad], ["idle", Tone.Muted], ["Needs you", Tone.You],
    ["Fixing what the gate blocked for 10m.", Tone.Info], ["no such state", Tone.None],
  ])("%s is %s", (word, tone) => expect(stateTone(word)).toBe(tone));

  it("lists every word once", () => expect(STATE_TONE.size).toBeGreaterThan(40));
});

describe("StateBadge", () => {
  it.each(Object.keys(TONE_MARK))("tone %s has its colour", (tone) => {
    render(<StateBadge tone={tone}>x</StateBadge>);
    expect(screen.getByTestId(BADGE).className).toContain(TONE_MARK[tone]);
  });

  it("takes the server's tone over the table, and the table when there is none", () => {
    render(<><StateBadge tone={Tone.Bad}>done</StateBadge><StateBadge>done</StateBadge></>);
    const [server, table] = screen.getAllByTestId(BADGE);
    expect(server!.className).toContain(TONE_MARK[Tone.Bad]);
    expect(table!.className).toContain(TONE_MARK[Tone.Ok]);
  });
});

describe("screens draw states as badges", () => {
  it("the goal header's facts line", () => {
    const Goals = screens[WorkKind.Goals]!;
    render(<Goals env={Fixture.goal()} />);
    const head = screen.getByRole("region", { name: WorkText.GoalLabel });
    const facts = within(head).getByText(WorkText.StateWord).closest("span")!;
    expect(within(facts).getByTestId(BADGE).textContent).not.toBe("");
  });

  it("the task's run state", () => {
    const Task = screens[TaskKind.Task]!;
    const env = Fixture.task();
    const state = (env.page as { Run: { State: string } }).Run.State;
    render(<Task env={env} />);
    expect(screen.getAllByTestId(BADGE).map((b) => b.textContent)).toContain(state);
  });
});

it("no component renders a state field as plain text (state_label, .State, the state word helpers)", () => {
  const bad: string[] = [];
  const walk = (dir: string) => {
    for (const n of readdirSync(dir)) {
      const p = join(dir, n);
      if (statSync(p).isDirectory()) {
        if (n !== "__tests__") walk(p);
      } else if (p.endsWith(".tsx")) {
        readFileSync(p, "utf8").split("\n").forEach((line, i) => {
          const shown = /\{(?!T\.)[\w.?]*(\.State|state_label)\}/.test(line) || /\b(runStateWord|childStateWord)\(/.test(line);
          if (shown && !line.includes("StateBadge")) bad.push(`${p}:${i + 1}`);
        });
      }
    }
  };
  walk("src");
  expect(bad).toEqual([]);
});
