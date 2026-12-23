import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { LOGIN_PATH, LoginField, NEXT_QUERY, REMEMBER_ON } from "../../constants.ts";
import { HTTP } from "../../lib/submit.ts";
import { Login } from "../../screens/login/Login.tsx";
import { LoginText } from "../../screens/login/text.ts";
import { jsonResponse } from "../envelope.ts";

const USER = "ann";
const PASS = "correct horse 1";
const NEXT = "/tasks?status=held";
const WRONG = "Wrong username or password.";

function fill(fetchImpl: typeof fetch, remember: boolean) {
  history.replaceState(null, "", `${LOGIN_PATH}?${NEXT_QUERY}=${encodeURIComponent(NEXT)}`);
  render(<Login fetchImpl={fetchImpl} />);
  fireEvent.change(screen.getByLabelText(LoginText.Username), { target: { value: USER } });
  fireEvent.change(screen.getByLabelText(LoginText.Password), { target: { value: PASS } });
  if (remember) fireEvent.click(screen.getByRole("checkbox", { name: LoginText.Remember }));
  fireEvent.click(screen.getByRole("button", { name: LoginText.Submit }));
}

function sentBody(f: ReturnType<typeof vi.fn>): URLSearchParams {
  const [url, init] = f.mock.calls[0] as [string, RequestInit];
  expect(url).toBe(LOGIN_PATH);
  return init.body as URLSearchParams;
}

describe("login screen", () => {
  it("posts the three fields, and remember=on only when ticked", async () => {
    for (const remember of [true, false]) {
      const f = vi.fn(async () => jsonResponse({ ok: false, status: HTTP.Unauthorized, error: WRONG }, HTTP.Unauthorized));
      fill(f as unknown as typeof fetch, remember);
      await waitFor(() => expect(f).toHaveBeenCalled());
      const b = sentBody(f);
      expect([b.get(LoginField.Username), b.get(LoginField.Password), b.get(LoginField.Next)]).toEqual([USER, PASS, NEXT]);
      expect(b.get(LoginField.Remember)).toBe(remember ? REMEMBER_ON : null);
      expect(b.has("csrf")).toBe(false);
      document.body.innerHTML = "";
    }
  });

  it("an error answer shows the alert, keeps the username and clears the password", async () => {
    const f = vi.fn(async () => jsonResponse({ ok: false, status: HTTP.Unauthorized, error: WRONG }, HTTP.Unauthorized));
    fill(f as unknown as typeof fetch, false);
    expect((await screen.findByRole("alert")).textContent).toBe(WRONG);
    expect((screen.getByLabelText(LoginText.Username) as HTMLInputElement).value).toBe(USER);
    expect((screen.getByLabelText(LoginText.Password) as HTMLInputElement).value).toBe("");
  });
});
