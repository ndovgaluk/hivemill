import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Envelope } from "../../../api.ts";
import { AuditText, FrameText, McpText, ModelsText, SearchText, SkillsText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { changeControls, expectReadOnly, renderSettings } from "./helpers.tsx";

/** Pages that change nothing: signed in, the only button is Sign out. */
const pages: [string, () => Envelope, () => Envelope, () => void][] = [
  ["Models", Fixture.settingsModels, Fixture.settingsModelsOut, () => {
    const rows = within(screen.getByRole("table", { name: ModelsText.Table })).getAllByRole("row");
    expect(rows.length).toBeGreaterThan(1);
    expect(screen.getAllByRole("link", { name: "Boss" })[0]!.getAttribute("href")).toBe("/settings/agents#agent-boss");
    expect(within(screen.getByRole("table", { name: ModelsText.PricesTable })).getAllByText("$20.000").length).toBeGreaterThan(0);
  }],
  ["Skills", Fixture.settingsSkills, Fixture.settingsSkillsOut, () => {
    expect(within(screen.getByRole("table", { name: SkillsText.Table })).getByText("ui-ux-pro-max")).toBeTruthy();
    expect(screen.getAllByText("Not installed").length).toBeGreaterThan(0);
  }],
  ["Connectors / MCP", Fixture.settingsMcp, Fixture.settingsMcpOut, () => {
    expect(within(screen.getByRole("table", { name: McpText.Table })).getByText("roles/hivemill/task.json.in")).toBeTruthy();
    expect(screen.getByText(McpText.NoServer)).toBeTruthy();
  }],
  ["Search", Fixture.settingsSearchQ, Fixture.settingsSearchOut, () => {
    const hit = screen.getByRole("link", { name: "Building counts as stuck after" });
    expect(hit.getAttribute("href")).toBe("/settings/limits#set-obs_stuck_dispatched_min");
    expect(screen.getByRole("heading", { name: SearchText.Matching("stuck") })).toBeTruthy();
  }],
  ["Audit", Fixture.settingsAudit, Fixture.settingsAuditOut, () => {
    expect(screen.getByText(AuditText.None)).toBeTruthy();
  }],
];

describe.each(pages)("Settings: %s", (_name, signedIn, signedOut, content) => {
  it("the page's rows render", () => {
    renderSettings(signedIn());
    content();
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(signedOut());
    expectReadOnly();
  });

  it("signed in: only the sign-out button, the page itself is read-only", () => {
    renderSettings(signedIn());
    expect(changeControls().map((b) => b.textContent)).toEqual([FrameText.SignOut]);
  });
});

it("Settings: Audit signed out asks for a sign-in", () => {
  renderSettings(Fixture.settingsAuditOut());
  expect(screen.getByText(AuditText.SignIn)).toBeTruthy();
});
