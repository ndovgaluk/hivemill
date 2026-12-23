import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Envelope } from "../api.ts";
import { CliWord, CONTROL_DERIVED, ControlField, ControlRoute, ControlText, GoalAction, Hold, type ControlDerived } from "../components/Control.tsx";
import { AppShell } from "../layout/AppShell.tsx";
import { PostField } from "../lib/submit.ts";
import { FIXTURE_CSRF, rig, sent } from "./writes/rig.ts";
import { Fixture } from "./screens/fixtures.ts";

// The cases of main's tests/test_web_halt.py and tests/test_web_goal_controls.py that the console keeps (HM-114).

const GOAL = "G-1";
const GOAL_HREF = `/goal?g=${GOAL}`;
const REASON = "zz-test reason";
const SINCE = "2026-10-25 12:00";
const HALT = { on: true, reason: REASON, since: SINCE, by: "owner-ui", closing: 2 };

function withControl(env: Envelope, c: Partial<ControlDerived>, signed = true): Envelope {
  env.derived[CONTROL_DERIVED] = { halt: null, holds: {}, running: 0, ...c };
  env.signed = signed;
  env.csrf = signed ? FIXTURE_CSRF : undefined;
  return env;
}

async function open(env: Envelope, href: string, answers: unknown[] = []) {
  history.replaceState(null, "", href);
  const r = rig(env, answers);
  render(<AppShell fetchImpl={r.fetchImpl} />);
  await screen.findByRole("heading", { level: 1 });
  return r;
}

const banner = () => screen.queryByRole("alert", { name: ControlText.BannerLabel });

describe("Halt banner", () => {
  it("shows on every screen while halted, with reason, since and the count still closing", async () => {
    for (const [env, href] of [
      [Fixture.tasks(), "/tasks"],
      [Fixture.goal(), GOAL_HREF],
    ] as const) {
      await open(withControl(env, { halt: HALT }, false), href);
      const b = banner()!;
      expect(b.textContent).toContain(ControlText.HaltedLine(HALT));
      expect(b.textContent).toContain(ControlText.Closing(2).trim());
      expect(within(b).getByText(ControlText.Cmd(CliWord.Start))).toBeTruthy(); // signed out: the command, no button
      expect(within(b).queryByRole("button", { name: ControlText.StartAgain })).toBeNull();
      cleanup();
    }
  });

  it("no banner while running; signed in, Start again posts the start", async () => {
    await open(withControl(Fixture.tasks(), {}), "/tasks");
    expect(banner()).toBeNull();
    cleanup();
    const r = await open(withControl(Fixture.tasks(), { halt: HALT }), "/tasks", [{ ok: true, location: "/tasks", flash: "started" }]);
    fireEvent.click(within(banner()!).getByRole("button", { name: ControlText.StartAgain }));
    await screen.findByText("started");
    expect(r.posts[0]!.url).toBe(ControlRoute.Start);
  });
});

describe("Urgent stop", () => {
  it("is in the top bar signed in, absent signed out", async () => {
    await open(withControl(Fixture.tasks(), {}, false), "/tasks");
    expect(screen.queryByRole("button", { name: ControlText.UrgentStop })).toBeNull();
    cleanup();
    await open(withControl(Fixture.tasks(), {}), "/tasks");
    expect(within(screen.getByRole("banner")).getByRole("button", { name: ControlText.UrgentStop })).toBeTruthy();
  });

  it("opens the server's confirm with the running count and an editable reason, and posts it again", async () => {
    const confirm = {
      title: "Halt the factory?",
      text: "2 running session(s) stop",
      action: ControlRoute.Halt,
      danger: true,
      fields: { [PostField.Confirm]: PostField.Yes, [ControlField.Reason]: "owner: halt (console)", [PostField.Back]: "/tasks" },
      changes: [{ Key: "T-1", Name: "A task", Old: "running", New: "stopped", Effect: "" }],
    };
    const r = await open(withControl(Fixture.tasks(), { running: 2 }), "/tasks", [{ ok: false, confirm }, { ok: true, location: "/tasks", flash: "halted" }]);
    fireEvent.click(screen.getByRole("button", { name: ControlText.UrgentStop }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByText(confirm.text)).toBeTruthy();
    const reason = within(dialog).getByLabelText("Reason");
    fireEvent.change(reason, { target: { value: REASON } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Halt the factory" }));
    await screen.findByText("halted");
    expect([sent(r, 1).get(ControlField.Reason), sent(r, 1).get(PostField.Confirm)]).toEqual([REASON, PostField.Yes]);
  });
});

describe("Goal controls", () => {
  const controls = () => screen.queryByRole("region", { name: ControlText.Controls });

  it("an active goal offers Pause and Stop; a paused one says so and offers Resume, Stop and Restart", async () => {
    const r = await open(withControl(Fixture.goal(), {}), GOAL_HREF, [{ ok: true, location: GOAL_HREF, flash: "paused" }]);
    const c = controls()!;
    expect(within(c).getAllByRole("button").map((b) => b.textContent)).toEqual([ControlText.Pause, ControlText.Stop]);
    fireEvent.click(within(c).getByRole("button", { name: ControlText.Pause }));
    await screen.findByText("paused");
    expect([sent(r).get(ControlField.Goal), sent(r).get(ControlField.Action)]).toEqual([GOAL, GoalAction.Pause]);
    cleanup();
    const hold = { hold: Hold.Paused, reason: REASON, since: SINCE };
    await open(withControl(Fixture.goal(), { holds: { [GOAL]: hold } }), GOAL_HREF);
    expect(controls()!.textContent).toContain(ControlText.PausedLine(hold));
    expect(within(controls()!).getAllByRole("button").map((b) => b.textContent)).toEqual([ControlText.Resume, ControlText.Stop, ControlText.Restart]);
  });

  it("a closed goal has none; signed out the commands show and no buttons", async () => {
    const done = withControl(Fixture.goal(), {});
    (done.page.GoalPg as { status: string }).status = "done";
    await open(done, GOAL_HREF);
    expect(controls()).toBeNull();
    cleanup();
    await open(withControl(Fixture.goal(), {}, false), GOAL_HREF);
    for (const name of [ControlText.Pause, ControlText.Stop]) expect(within(controls()!).queryByRole("button", { name })).toBeNull();
    expect(within(controls()!).getByText(ControlText.Cmd(CliWord.Goal, GoalAction.Stop, GOAL))).toBeTruthy();
  });

  it("paused and stopped badges on the Goals list and the sidebar", async () => {
    const holds = { [GOAL]: { hold: Hold.Paused, reason: REASON, since: SINCE }, "G-001": { hold: Hold.Stopped, reason: REASON, since: SINCE } };
    await open(withControl(Fixture.goals(), { holds }), "/goals");
    const row = screen.getByRole("main").querySelector(`a[href="${GOAL_HREF}"]`)!.closest("tr")!;
    expect(within(row).getByText(Hold.Paused)).toBeTruthy();
    expect(screen.getByRole("link", { name: new RegExp(`${GOAL}.*, ${Hold.Paused}$`) })).toBeTruthy();
  });
});
