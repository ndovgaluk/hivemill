import { fireEvent, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";

import { FrameText } from "../../../screens/settings/text.ts";
import { LIVE_Q } from "../../../screens/settings/liveSearch.ts";
import { Fixture } from "../fixtures.ts";
import { renderSettings } from "./helpers.tsx";
import { Ctl } from "../../../lib/controls.ts";
import { PanelsCls } from "../../../screens/settings/parts.tsx";

const THEME = "theme";

describe("Settings frame", () => {
  beforeEach(() => window.history.replaceState(null, "", "/")); // the live search writes its query into the URL

  it("tabs in upstream's order, current marked", () => {
    renderSettings(Fixture.settingsAgents());
    const links = within(screen.getByRole("navigation", { name: FrameText.CategoriesNav })).getAllByRole("link");
    expect(links.map((a) => a.textContent)).toEqual(["Limits", "Projects", "Agents", "Models", "Review bot", "Machines", "Skills & plugins", "Connectors / MCP", "Guardrails", "API keys & secrets", "Notifications", "Audit", "Fork", "Files", "Built-in", "Users"]);
    expect(links.filter((a) => a.getAttribute("aria-current")).map((a) => a.textContent)).toEqual(["Agents"]);
    expect(links[0]!.getAttribute("href")).toBe("/settings/limits");
  });

  // live search, the owner's own check: "theme" finds the Theme selection
  it("signed out, the live search box stays usable: it only reads", () => {
    renderSettings(Fixture.settingsProjectsOut());
    expect((screen.getByRole("searchbox", { name: FrameText.Search }) as HTMLInputElement).disabled).toBe(false);
  });

  it("live search highlights only the tabs with matches and says so on a tab without", () => {
    renderSettings(Fixture.settingsAgents());
    fireEvent.change(screen.getByRole("searchbox", { name: FrameText.Search }), { target: { value: THEME } });
    const tabs = within(screen.getByRole("navigation", { name: FrameText.CategoriesNav })).getAllByRole("link");
    expect(tabs.filter((a) => a.dataset.hit).map((a) => a.textContent)).toEqual(["Fork"]);
    expect(screen.getByRole("status").textContent).toBe(FrameText.NoHitHere(THEME));
    expect(new URL(tabs.at(-1)!.getAttribute("href")!, "http://x").searchParams.get(LIVE_Q)).toBe(THEME);
  });

  it("live search on a tab shows only the matching settings, clearing shows all again", () => {
    renderSettings(Fixture.settingsFork());
    const box = screen.getByRole("searchbox", { name: FrameText.Search });
    const rows = () => Array.from(document.querySelectorAll<HTMLElement>("[id^='set-']")).filter((r) => !r.closest("[hidden]")).map((r) => r.id);
    const all = rows();
    fireEvent.change(box, { target: { value: THEME } });
    expect(rows()).toEqual(["set-fork_theme"]);
    fireEvent.change(box, { target: { value: "" } });
    expect(rows()).toEqual(all);
  });

  it("signed in shows the sign-out button; signed out the login command", () => {
    renderSettings(Fixture.settingsProjects());
    expect(screen.getByText(FrameText.SignedSummary)).toBeTruthy();
    expect(screen.getByRole("button", { name: FrameText.SignOut })).toBeTruthy();
    document.body.innerHTML = "";
    renderSettings(Fixture.settingsProjectsOut());
    expect(screen.getByText(FrameText.OutSummary)).toBeTruthy();
    expect(screen.getByText(FrameText.LoginCmd)).toBeTruthy();
  });

  // HM-156: the panels share one two-column wrapper and every setting row the one hover class
  it.each([
    ["Limits", Fixture.settingsLimits],
    ["Fork", Fixture.settingsFork],
  ])("%s: panels in the shared wrapper, rows with the shared highlight", (_name, fixture) => {
    renderSettings(fixture());
    const panels = screen.getAllByRole("region");
    expect(panels.length).toBeGreaterThan(1);
    for (const p of panels) expect(p.parentElement?.className).toBe(PanelsCls.Many);
    const rows = document.querySelectorAll(`[class*="${Ctl.Row}"]`);
    expect(rows.length).toBeGreaterThan(1);
  });
});
