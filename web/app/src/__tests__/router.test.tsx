import { act } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { CLASSIC_QUERY, PAGE_API } from "../constants.ts";
import { AppShell } from "../layout/AppShell.tsx";
import { screens } from "../screens/registry.ts";
import { Kind, Path, envelope, jsonResponse } from "./envelope.ts";

const TITLE = { Tasks: "Tasks", Goals: "Goals", Unknown: "Somewhere" } as const;
const SCREEN_TEXT = "tasks screen body";

afterEach(() => {
  delete screens[Kind.Tasks];
  history.replaceState(null, "", "/");
});

describe("router", () => {
  it("renders the screen registered for the path", async () => {
    screens[Kind.Tasks] = () => <p>{SCREEN_TEXT}</p>;
    history.replaceState(null, "", Path.Tasks);
    const fetchImpl = vi.fn(async () => jsonResponse(envelope(Kind.Tasks, Path.Tasks, TITLE.Tasks)));
    render(<AppShell fetchImpl={fetchImpl} />);
    expect(await screen.findByText(SCREEN_TEXT)).toBeTruthy();
    expect(fetchImpl).toHaveBeenCalledWith(PAGE_API + Path.Tasks, expect.anything());
  });

  it("an unknown kind shows the fallback screen with a link to the classic page", async () => {
    history.replaceState(null, "", Path.Goals);
    const fetchImpl = vi.fn(async () => jsonResponse(envelope(Kind.Unknown, Path.Goals, TITLE.Unknown)));
    render(<AppShell fetchImpl={fetchImpl} />);
    const link = await screen.findByRole("link", { name: new RegExp(`${TITLE.Unknown} in the classic console`) });
    expect(link.getAttribute("href")).toBe(`${Path.Goals}?${CLASSIC_QUERY.Name}=${CLASSIC_QUERY.On}`);
  });

  it("a link click with the same origin navigates without a full load and fetches the new page JSON", async () => {
    history.replaceState(null, "", Path.Tasks);
    const fetchImpl = vi.fn(async (input: RequestInfo | URL) =>
      String(input).endsWith(Path.Goals)
        ? jsonResponse(envelope(Kind.Goals, Path.Goals, TITLE.Goals))
        : jsonResponse(envelope(Kind.Tasks, Path.Tasks, TITLE.Tasks)),
    );
    render(<AppShell fetchImpl={fetchImpl} />);
    const goals = await screen.findByRole("link", { name: TITLE.Goals });
    const ok = fireEvent.click(goals);
    expect(ok).toBe(false); // default prevented: no full load
    expect(await screen.findByRole("heading", { name: TITLE.Goals })).toBeTruthy();
    expect(location.pathname).toBe(Path.Goals);
    expect(fetchImpl).toHaveBeenLastCalledWith(PAGE_API + Path.Goals, expect.anything());
    await act(async () => {
      history.back();
      await new Promise((r) => setTimeout(r, 20));
    });
    expect(location.pathname).toBe(Path.Tasks);
  });

  it("a link to a classic page or with a modifier key is left to the browser", async () => {
    history.replaceState(null, "", Path.Tasks);
    const fetchImpl = vi.fn(async () => jsonResponse(envelope(Kind.Unknown, Path.Tasks, TITLE.Tasks)));
    render(<AppShell fetchImpl={fetchImpl} />);
    const classic = await screen.findByRole("link", { name: /classic console/ });
    classic.addEventListener("click", (e) => e.preventDefault()); // jsdom would try to load it
    fireEvent.click(classic);
    const work = screen.getByRole("link", { name: "Work" });
    work.addEventListener("click", (e) => e.preventDefault());
    fireEvent.click(work, { ctrlKey: true });
    expect(fetchImpl).toHaveBeenCalledTimes(1);
  });
});
