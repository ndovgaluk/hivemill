import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { FetchError, fetchPage, pageJSONAddress } from "../api.ts";
import { KIT_QUERY, PAGE_API } from "../constants.ts";
import { AppShell } from "../layout/AppShell.tsx";
import { THEME_STORAGE_KEY, Theme } from "../theme.ts";
import { Kind, Path, envelope, jsonResponse } from "./envelope.ts";

const TITLE = "Tasks";
const ORDER = ["Home", "Work", "Insights", "Settings"];

function renderTasks(fetchImpl = vi.fn(async () => jsonResponse(envelope(Kind.Tasks, Path.Tasks, TITLE))), search = "") {
  history.replaceState(null, "", Path.Tasks + search);
  render(<AppShell fetchImpl={fetchImpl} />);
  return fetchImpl;
}

describe("app shell", () => {
  it("sidebar shows the primary navigation from the envelope in order", async () => {
    renderTasks();
    const nav = await screen.findByRole("navigation", { name: "Console" });
    expect(within(nav).getAllByRole("link").map((a) => a.textContent)).toEqual(ORDER);
  });

  it("current item is marked", async () => {
    renderTasks();
    const nav = await screen.findByRole("navigation", { name: "Console" });
    expect(within(nav).getByRole("link", { name: "Work" }).getAttribute("aria-current")).toBe("true");
    expect(within(nav).getByRole("link", { name: "Home" }).getAttribute("aria-current")).toBeNull();
  });

  it("theme switch sets the class and stores it", async () => {
    renderTasks();
    const group = await screen.findByRole("group", { name: "Theme" });
    fireEvent.click(within(group).getByRole("button", { name: Theme.Gray }));
    expect(document.documentElement.classList.contains(Theme.Gray)).toBe(true);
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe(Theme.Gray);
  });

  it("load error shows the error state with a retry", async () => {
    let calls = 0;
    const fetchImpl = vi.fn(async () => {
      calls++;
      if (calls === 1) throw new TypeError("offline");
      return jsonResponse(envelope(Kind.Tasks, Path.Tasks, TITLE));
    });
    renderTasks(fetchImpl);
    const alert = await screen.findByRole("alert");
    fireEvent.click(within(alert).getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("heading", { name: TITLE })).toBeTruthy();
  });

  it("shows the kit gallery with the kit query", async () => {
    renderTasks(undefined, `?${KIT_QUERY.Name}=${KIT_QUERY.On}`);
    expect(await screen.findByRole("region", { name: "Fork UI kit" })).toBeTruthy();
  });
});

describe("fetchPage", () => {
  it("reads settings pages at their own address and others under the twin prefix", () => {
    expect(pageJSONAddress("/settings/limits")).toBe("/settings/limits");
    expect(pageJSONAddress("/tasks?status=held")).toBe(`${PAGE_API}/tasks?status=held`);
  });

  it("follows a redirect to the target page", async () => {
    const r = await fetchPage("/goal", async () => jsonResponse(envelope(Kind.Goals, Path.Goals, TITLE), 200, `http://localhost${PAGE_API}${Path.Goals}`));
    expect(r.ok && r.href).toBe(Path.Goals);
  });

  it("types an answer without an envelope as an error", async () => {
    const r = await fetchPage("/x", async () => jsonResponse({ error: "not a page" }, 404));
    expect(r).toEqual({ ok: false, error: FetchError.Status, status: 404, message: "not a page" });
    const n = await fetchPage("/x", async () => new Response("<p>", { status: 500 }));
    expect(!n.ok && n.error).toBe(FetchError.NotJson);
  });
});
