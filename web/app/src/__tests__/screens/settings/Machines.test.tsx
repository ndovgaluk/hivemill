import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { MachinesText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings, rowOf } from "./helpers.tsx";

describe("Settings: Machines", () => {
  it("capacity, the machine card and the add checklist render", () => {
    renderSettings(Fixture.settingsMachines());
    expect((screen.getByLabelText("Memory floor, this machine") as HTMLInputElement).value).toBe("1024");
    expect(within(rowOf("Memory available")).getByText("8.0 GB")).toBeTruthy();
    expect(screen.getByRole("heading", { name: /This machine box-a/ })).toBeTruthy();
    expect(screen.getByRole("heading", { name: MachinesText.AddSecond })).toBeTruthy();
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsMachinesOut());
    expectReadOnly();
    expect(within(rowOf("Sessions at one time")).getByText("2")).toBeTruthy();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsMachines());
    expect(screen.getAllByRole("button", { name: /^Save / }).length).toBeGreaterThan(1); // each capacity row saves alone
    expect(screen.getByRole("button", { name: MachinesText.SaveLabelOf("box-a") })).toBeTruthy();
  });
});
