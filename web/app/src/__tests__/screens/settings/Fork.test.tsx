import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Envelope } from "../../../api.ts";
import { AppShell } from "../../../layout/AppShell.tsx";
import { FrameText, ForkText } from "../../../screens/settings/text.ts";
import { CIGate, ForkField, ForkKind, ProjectGateField, type ConsoleView, type ForkRow } from "../../../screens/settings/types.ts";
import { FIXTURE_CSRF, rig, sent, tokenOf } from "../../writes/rig.ts";
import { Fixture } from "../fixtures.ts";
import { renderSettings } from "./helpers.tsx";

const FORK = "/settings/fork";
const CONSOLE = "Sign-in";
const TSR = "Taskosaur web address";
const BAD_URL = "javascript:alert(1)";
const URL_ERR = "tsr_web_url must be an http or https address";
const REPLACED = 7;

const forkOf = (env: Envelope) => (env.page.Console as ConsoleView).Fork!;
/** Groups come in name order; the console's rows are in their own group. */
const consoleGroup = (env: Envelope) => forkOf(env).groups!.find((g) => g.rows?.some((r) => r.key === "console_sign_in"))!;

/** A switch and an int row beside the registry's two, so every control kind is drawn. */
function withAllKinds(env: Envelope): Envelope {
  const g = consoleGroup(env);
  const base = g.rows![0]!;
  const extra: ForkRow[] = [
    { ...base, key: "zz_switch", label: "A switch", kind: ForkKind.Switch, options: null, value: "0", default: "0" },
    { ...base, key: "zz_int", label: "A number", kind: ForkKind.Int, options: null, min: 1, max: 9, value: "3", default: "3" },
  ];
  g.rows = [...g.rows!, ...extra];
  return env;
}

async function openFork(env: Envelope, answers: unknown[]) {
  history.replaceState(null, "", FORK);
  const r = rig(env, answers);
  render(<AppShell fetchImpl={r.fetchImpl} />);
  await screen.findByLabelText(TSR);
  return r;
}

describe("Fork settings tab", () => {
  it("each row shows label, key, help, current value and default, with the control of its kind", () => {
    renderSettings(withAllKinds(Fixture.settingsFork()));
    const row = document.getElementById("set-console_sign_in")!;
    expect(within(row).getByText("console_sign_in")).toBeTruthy();
    expect(within(row).getByText(/anyone who reaches the console/)).toBeTruthy();
    expect(within(row).getByText(new RegExp(ForkText.Current("on")))).toBeTruthy();
    const select = screen.getByLabelText(CONSOLE) as HTMLSelectElement;
    expect([...select.options].map((o) => o.textContent)).toEqual(["Off: open console", "On: one-time sign-in link"]);
    expect(screen.getByRole("switch", { name: "A switch" })).toBeTruthy();
    const n = screen.getByLabelText("A number") as HTMLInputElement;
    expect([n.type, n.min, n.max]).toEqual(["number", "1", "9"]);
    expect((screen.getByLabelText(TSR) as HTMLInputElement).type).toBe("url");
  });

  it("signed out: controls disabled, the CLI command shown for each row, the sign-in hint", () => {
    renderSettings(Fixture.settingsForkOut());
    expect((screen.getByLabelText(CONSOLE) as HTMLSelectElement).disabled).toBe(true);
    expect(screen.queryByRole("button", { name: ForkText.SaveLabel(CONSOLE) })).toBeNull();
    expect(screen.getByText("hivemill config console_sign_in VALUE")).toBeTruthy();
    expect(screen.getByText(ForkText.SignedOut)).toBeTruthy();
    expect(screen.getByText(FrameText.LoginCmd)).toBeTruthy();
  });

  it("signed in: Save posts key and value with the token", async () => {
    const r = await openFork(Fixture.settingsFork(), [{ ok: true, location: FORK, flash: "Saved 1 change." }]);
    fireEvent.change(screen.getByRole("combobox", { name: CONSOLE }), { target: { value: "off" } });
    fireEvent.click(screen.getByRole("button", { name: ForkText.SaveLabel(CONSOLE) }));
    await screen.findByText("Saved 1 change.");
    expect(r.posts[0]!.url).toBe(FORK);
    expect([sent(r).get(ForkField.Key), sent(r).get(ForkField.Value), tokenOf(r)]).toEqual(["console_sign_in", "off", FIXTURE_CSRF]);
  });

  it("merge gate per project: one row per project, Save posts the project and the chosen mode", async () => {
    const env = Fixture.settingsFork();
    const gates = forkOf(env).project_gates!;
    const project = gates.rows![0]!.project;
    const r = await openFork(env, [{ ok: true, location: FORK, flash: "Saved 1 change." }]);
    const sec = screen.getByRole("region", { name: ForkText.GateTitle });
    expect(within(sec).getAllByRole("combobox")).toHaveLength(gates.rows!.length);
    fireEvent.change(within(sec).getByRole("combobox", { name: ForkText.GateLabel(project) }), { target: { value: CIGate.Local } });
    fireEvent.click(within(sec).getByRole("button", { name: ForkText.SaveLabel(ForkText.GateLabel(project)) }));
    await screen.findByText("Saved 1 change.");
    expect(r.posts[0]!.url).toBe(gates.action);
    expect([sent(r).get(ProjectGateField.Project), sent(r).get(ProjectGateField.Mode), tokenOf(r)]).toEqual([project, CIGate.Local, FIXTURE_CSRF]);
  });

  it("422 shows the error under the row and keeps the entered value", async () => {
    const back = Fixture.settingsFork();
    const row = consoleGroup(back).rows!.find((x) => x.key === "tsr_web_url")!;
    Object.assign(row, { err: URL_ERR, entered: BAD_URL });
    await openFork(Fixture.settingsFork(), [{ ok: false, status: 422, error: "Nothing was saved.", page: back }]);
    fireEvent.change(screen.getByLabelText(TSR), { target: { value: BAD_URL } });
    fireEvent.click(screen.getByRole("button", { name: ForkText.SaveLabel(TSR) }));
    expect((await screen.findByText(URL_ERR)).getAttribute("role")).toBe("alert");
    expect((screen.getByLabelText(TSR) as HTMLInputElement).value).toBe(BAD_URL);
  });

  it("replaced switches group lists seven rows, read-only, each with what replaced it; the tab is current", () => {
    renderSettings(Fixture.settingsFork());
    const f = forkOf(Fixture.settingsFork());
    const sec = screen.getByRole("region", { name: f.replaced_title });
    expect(within(sec).getAllByRole("term")).toHaveLength(REPLACED);
    expect(within(sec).getByText(f.replaced![0]!.now)).toBeTruthy();
    expect(within(sec).queryAllByRole("button")).toHaveLength(0);
    const nav = screen.getByRole("navigation", { name: FrameText.CategoriesNav });
    expect(within(nav).getByRole("link", { name: "Fork" }).getAttribute("aria-current")).toBe("page");
  });
});
