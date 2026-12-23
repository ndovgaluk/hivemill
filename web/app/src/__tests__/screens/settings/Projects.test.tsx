import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { ProjectsText } from "../../../screens/settings/text.ts";
import { SetField } from "../../../screens/settings/types.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings } from "./helpers.tsx";

describe("Settings: Projects", () => {
  it("the page's rows render with name and state", () => {
    renderSettings(Fixture.settingsProjects());
    const rows = within(screen.getByRole("table", { name: ProjectsText.Table })).getAllByRole("row");
    expect(within(rows[1]!).getByRole("rowheader").textContent).toBe("www ");
    expect(within(rows[1]!).getByText(ProjectsText.On)).toBeTruthy();
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsProjectsOut());
    expectReadOnly();
    expect(screen.queryByRole("columnheader", { name: ProjectsText.Change })).toBeNull();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsProjects());
    const off = screen.getByRole("button", { name: `${ProjectsText.TurnOff} www` }) as HTMLButtonElement;
    expect([off.name, off.value]).toEqual([SetField.Op, ProjectsText.Op.Disable]);
  });
});
