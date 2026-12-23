import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { BuiltinText, FrameText } from "../../../screens/settings/text.ts";
import { BUILTIN_LIST_SEP, BuiltinGroup, BuiltinKind, PriceField, SetField, SetTab, type BuiltinPage } from "../../../screens/settings/types.ts";
import { Fixture } from "../fixtures.ts";
import { renderSettings, rowOf } from "./helpers.tsx";

const IDLE_KEY = "session_idle_min";
const IDLE_LABEL = "Idle session window (minutes)";
const LIST_KEY = "cursor_models";
const NEW_MODEL = "model-new";
const REFUSED = "session_idle_min must be a whole number from 1 to 240";

const pageOf = (env: ReturnType<typeof Fixture.settingsBuiltin>) => (env.page.Console as { Builtin: BuiltinPage }).Builtin;

describe("Settings: Built-in (HM-174)", () => {
  it("the tab is listed and the keys render by group, each with a control and its help", () => {
    const env = Fixture.settingsBuiltin();
    renderSettings(env);
    expect(screen.getByRole("link", { name: "Built-in" }).getAttribute("href")).toMatch(new RegExp(`/settings/${SetTab.Builtin}`));
    for (const g of pageOf(env).groups) {
      expect(screen.getByRole("heading", { name: BuiltinText.Group[g.name] })).toBeTruthy();
      for (const r of g.rows) expect(document.getElementById(`set-${r.key}`), r.key).toBeTruthy();
    }
    const row = rowOf(IDLE_LABEL);
    expect((within(row).getByRole("textbox", { name: IDLE_LABEL }) as HTMLInputElement).value).toBe("15");
    expect(within(row).getByText(/Default: 15\./)).toBeTruthy();
    expect(within(row).getByRole("button", { name: FrameText.SaveOne(IDLE_KEY) })).toBeTruthy();
  });

  it("a value outside the range shows the server's 422 next to the row", async () => {
    const fetchImpl = (async () => new Response(JSON.stringify({ ok: false, status: 422, error: REFUSED }), { status: 422, headers: { "Content-Type": "application/json" } })) as unknown as typeof fetch;
    renderSettings(Fixture.settingsBuiltin(), fetchImpl);
    const row = rowOf(IDLE_LABEL);
    fireEvent.change(within(row).getByRole("textbox", { name: IDLE_LABEL }), { target: { value: "0" } });
    fireEvent.click(within(row).getByRole("button", { name: FrameText.SaveOne(IDLE_KEY) }));
    await waitFor(() => expect(within(row).getByRole("alert").textContent).toMatch(REFUSED));
  });

  it("the ui group's keys sit under its heading, each with a field and, once changed, Reset to default (HM-175)", () => {
    const env = Fixture.settingsBuiltin();
    const ui = pageOf(env).groups.find((g) => g.name === BuiltinGroup.UI)!;
    expect(ui.rows.length).toBeGreaterThan(0);
    const first = ui.rows[0]!;
    first.changed = true;
    renderSettings(env);
    const section = screen.getByRole("heading", { name: BuiltinText.Group[BuiltinGroup.UI] }).closest("section")!;
    for (const r of ui.rows) expect(within(section).getByRole("textbox", { name: r.label })).toBeTruthy();
    expect(within(section).getByRole("button", { name: FrameText.ResetLabel(first.key) })).toBeTruthy();
  });

  it("cursor_models is an editable list: remove, reorder, add, then one Save posts the list; Reset once changed (HM-176)", async () => {
    const posts: string[] = [];
    const fetchImpl = (async (_url: string, init: RequestInit) => {
      posts.push(String(init.body));
      return new Response(JSON.stringify({ ok: true, location: "/settings/builtin" }), { headers: { "Content-Type": "application/json" } });
    }) as unknown as typeof fetch;
    const env = Fixture.settingsBuiltin();
    const row = pageOf(env).groups.flatMap((g) => g.rows).find((r) => r.key === LIST_KEY)!;
    expect(row.kind).toBe(BuiltinKind.List);
    row.changed = true;
    const [a, b, c] = row.value.split(BUILTIN_LIST_SEP);
    renderSettings(env, fetchImpl);
    const box = document.getElementById(`set-${LIST_KEY}`)!;
    fireEvent.click(within(box).getByRole("button", { name: BuiltinText.Remove(a!) }));
    fireEvent.click(within(box).getByRole("button", { name: BuiltinText.Up(c!) }));
    fireEvent.change(within(box).getByRole("textbox", { name: BuiltinText.NewEntry(LIST_KEY) }), { target: { value: NEW_MODEL } });
    fireEvent.click(within(box).getByRole("button", { name: BuiltinText.Add }));
    expect(within(box).getByRole("button", { name: FrameText.ResetLabel(LIST_KEY) })).toBeTruthy();
    fireEvent.click(within(box).getByRole("button", { name: BuiltinText.SaveList }));
    await waitFor(() => expect(posts.length).toBe(1));
    const body = new URLSearchParams(posts[0]);
    expect([body.get(SetField.Key), body.get(SetField.Value)]).toEqual([LIST_KEY, [c, b, NEW_MODEL].join(BUILTIN_LIST_SEP)]);
  });

  it("the pinned tool versions are shown as information, with no field (HM-176)", () => {
    const env = Fixture.settingsBuiltin();
    renderSettings(env);
    const section = screen.getByRole("heading", { name: BuiltinText.PinnedTitle }).closest("section")!;
    const pinned = pageOf(env).pinned!;
    expect(pinned.length).toBeGreaterThan(0);
    for (const p of pinned) expect(within(section).getByText(p.version)).toBeTruthy();
    expect(within(section).queryByRole("textbox")).toBeNull();
  });

  it("model_prices renders one number field per model and price kind", () => {
    const env = Fixture.settingsBuiltin();
    renderSettings(env);
    const prices = pageOf(env).groups.flatMap((g) => g.rows).find((r) => r.key === "model_prices")!;
    const models = Object.keys(JSON.parse(prices.value) as object);
    expect(models.length).toBeGreaterThan(0);
    for (const m of models)
      for (const f of Object.values(PriceField)) expect(screen.getByRole("spinbutton", { name: BuiltinText.PriceLabel(m, BuiltinText.Price[f]!) })).toBeTruthy();
  });
});
