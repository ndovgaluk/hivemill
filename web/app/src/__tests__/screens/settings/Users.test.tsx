import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Envelope } from "../../../api.ts";
import { Role } from "../../../constants.ts";
import { AppShell } from "../../../layout/AppShell.tsx";
import { AccountText, UsersText } from "../../../screens/settings/text.ts";
import { SetAction, SetField, type ConsoleView, type SettingsDerived } from "../../../screens/settings/types.ts";
import { Fixture } from "../fixtures.ts";
import { rig, sent } from "../../writes/rig.ts";

const USERS = "/settings/users";
const ACCOUNT = "/settings/account";
const ADA = "ada";
const BOB = "bob";
const CARL = "carl";
const PASS = "a long password 1";

const consoleOf = (env: Envelope) => env.page.Console as ConsoleView;
const settingsOf = (env: Envelope) => env.derived.settings as SettingsDerived;

async function open(env: Envelope, answers: unknown[] = []) {
  history.replaceState(null, "", USERS);
  const r = rig(env, answers);
  render(<AppShell fetchImpl={r.fetchImpl} />);
  await screen.findByRole("table", { name: UsersText.Table });
  return r;
}

const rowOf = (name: string) => screen.getByRole("rowheader", { name: new RegExp(`^${name}`) }).closest("tr") as HTMLElement;

describe("settings: users", () => {
  it("shows the rows with their guards: last super admin and yourself", async () => {
    const env = Fixture.settingsUsers();
    consoleOf(env).Users!.rows.find((u) => u.name === BOB)!.self = true;
    await open(env);
    const ada = within(rowOf(ADA));
    expect(ada.getByText(UsersText.LastSuper)).toBeTruthy();
    expect(ada.queryByRole("button", { name: UsersText.Disable })).toBeNull();
    expect(ada.queryByRole("button", { name: UsersText.DeleteOf(ADA) })).toBeNull();
    expect((ada.getByRole("combobox", { name: UsersText.RoleOf(ADA) }) as HTMLSelectElement).disabled).toBe(true);
    const bob = within(rowOf(BOB));
    expect(bob.getByText(UsersText.Disabled)).toBeTruthy();
    expect(bob.getByText(UsersText.You)).toBeTruthy();
    expect(bob.queryByRole("button", { name: UsersText.DeleteOf(BOB) })).toBeNull();
    expect(bob.queryByRole("button", { name: UsersText.Enable })).toBeNull();
  });

  it("the add form posts op=add with name, role and password", async () => {
    const r = await open(Fixture.settingsUsers(), [{ ok: true, location: USERS, flash: `Added ${CARL}.` }]);
    const form = within(screen.getByRole("form", { name: UsersText.AddTitle }));
    fireEvent.change(form.getByLabelText(UsersText.Name), { target: { value: CARL } });
    fireEvent.change(form.getByLabelText(UsersText.Password), { target: { value: PASS } });
    fireEvent.click(form.getByRole("button", { name: UsersText.Add }));
    await waitFor(() => expect(r.posts).toHaveLength(1));
    const b = sent(r);
    expect(r.posts[0]!.url).toBe(settingsOf(Fixture.settingsUsers()).actions[SetAction.Users]);
    expect([b.get(SetField.Op), b.get(UsersText.Field.Name), b.get(UsersText.Field.Role), b.get(UsersText.Field.Password)]).toEqual([UsersText.Op.Add, CARL, Role.Admin, PASS]);
  });

  it("the account block's forget button posts op=forget", async () => {
    const env = Fixture.settingsUsers();
    env.user = { name: ADA, role: Role.Super, remembered: true };
    settingsOf(env).actions[SetAction.Account] = ACCOUNT;
    const r = await open(env, [{ ok: true, location: USERS, flash: "" }]);
    fireEvent.click(screen.getByRole("button", { name: AccountText.Forget }));
    await waitFor(() => expect(r.posts).toHaveLength(1));
    expect(r.posts[0]!.url).toBe(ACCOUNT);
    expect(sent(r).get(SetField.Op)).toBe(AccountText.Op.Forget);
  });
});
