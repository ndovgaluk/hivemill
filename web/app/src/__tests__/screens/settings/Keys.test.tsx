import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { KeysText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings } from "./helpers.tsx";

const STORED_NAME = "FORK_TEST_KEY"; // forkTestEnvName in fork_screen_fixtures_test.go
const STORED_TEXT = "fork-secret-value-4711"; // forkTestEnvValue: stored, and never in the envelope

describe("Settings: API keys & secrets", () => {
  it("secret values are never rendered, only names", () => {
    const env = Fixture.settingsKeys();
    expect(JSON.stringify(env)).not.toContain(STORED_TEXT);
    renderSettings(env);
    const stored = screen.getByRole("table", { name: KeysText.StoredTable });
    expect(within(stored).getByText(STORED_NAME)).toBeTruthy();
    expect(document.body.innerHTML).not.toContain(STORED_TEXT);
    const value = screen.getByLabelText(KeysText.Value) as HTMLInputElement;
    expect([value.type, value.value]).toEqual(["password", ""]);
  });

  it("the page's tables render with name, use and state", () => {
    renderSettings(Fixture.settingsKeys());
    const rows = within(screen.getByRole("table", { name: KeysText.FactoryTable })).getAllByRole("row");
    expect(within(rows[1]!).getAllByRole("cell").map((c) => c.textContent)).toEqual(["gh and git push: pull requests, checks and merges", KeysText.NotSet, "gh login file", ""]);
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsKeysOut());
    expectReadOnly();
    expect(screen.getByText(KeysText.SignIn)).toBeTruthy();
    expect(screen.queryByText(STORED_NAME)).toBeNull();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsKeys());
    expect(screen.getByRole("button", { name: KeysText.DeleteOf(STORED_NAME) })).toBeTruthy();
    expect(screen.getByRole("button", { name: KeysText.Save })).toBeTruthy();
  });
});
