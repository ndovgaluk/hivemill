import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { Envelope, NavGroup, NavListItem, NavLists } from "../api.ts";
import { Sidebar } from "../layout/Sidebar.tsx";
import { NavStore, NavText } from "../layout/SidebarLists.tsx";
import { NavKey, SidebarWidth, WIDTH_STORAGE_KEY } from "../layout/navStyle.ts";
import { FORK_SETTINGS_PATH, FORK_SIDEBAR_WIDTH_KEY, ForkField } from "../screens/settings/types.ts";
import { Fixture } from "./screens/fixtures.ts";

const item = (id: string, extra: Partial<NavListItem> = {}): NavListItem => ({
  id,
  title: `title ${id}`,
  status: "active",
  label: "Active",
  tone: "",
  href: `/goal?g=${id}`,
  aria: `Active, ${id}`,
  done: 1,
  total: 2,
  ...extra,
});

function withLists(over: Partial<NavLists["goals"]> = {}, tasks: Partial<NavLists["tasks"]> = {}): Envelope {
  const env = Fixture.tasks();
  env.nav.lists = {
    goals: { shown: [item("G-1")], more: 0, more_label: "more active", more_href: "/goals", done: [item("G-9")], stopped: [], ...over },
    tasks: { shown: [item("T-1", { href: "/task?k=a%2FT-1", goal: "G-1" })], more: 0, more_label: "more in work", more_href: "/tasks", done: [item("T-7", { href: "/task?k=a%2FT-7" })], ...tasks },
  };
  return env;
}

const ITEMS = 10;
const STEP_X = 100;

describe("sidebar (HM-155)", () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => vi.unstubAllGlobals());

  it("draws the three groups from the nav data, each item with its icon, one current", () => {
    const env = Fixture.tasks();
    render(<Sidebar env={env} />);
    const nav = screen.getByRole("navigation", { name: "Console" });
    expect(within(nav).getAllByRole("heading").map((h) => h.textContent)).toEqual(env.nav.groups!.map((g) => g.name));
    const items = env.nav.groups!.flatMap((g) => g.items);
    expect(items).toHaveLength(ITEMS);
    for (const it of items) expect(within(nav).getByRole("link", { name: it.label }).querySelector("svg")).toBeTruthy();
    const current = within(nav).getAllByRole("link").filter((a) => a.getAttribute("aria-current") === "page" && items.some((i) => i.label === a.textContent));
    expect(current.map((a) => a.textContent)).toEqual([items.find((i) => i.key === NavKey.Tasks)!.label]);
  });

  it("a group heading folds its items, keeps the current page's item and the choice (scope 17)", () => {
    const env = Fixture.tasks();
    const [work, insights] = env.nav.groups! as [NavGroup, NavGroup];
    const { unmount } = render(<Sidebar env={env} />);
    fireEvent.click(screen.getByRole("button", { name: NavText.HideGroup(insights.name) }));
    for (const it of insights.items) expect(screen.queryByRole("link", { name: it.label })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: NavText.HideGroup(work.name) }));
    const kept = work.items.filter((i) => i.current).map((i) => i.label);
    expect(work.items.filter((i) => screen.queryByRole("link", { name: i.label })).map((i) => i.label)).toEqual(kept);
    unmount();
    render(<Sidebar env={env} />);
    expect(screen.getByRole("button", { name: NavText.ShowGroup(insights.name) }).getAttribute("aria-expanded")).toBe("false");
  });

  it("the + on the Goals row shows and hides the finished goals and keeps the choice", () => {
    render(<Sidebar env={withLists()} />);
    expect(screen.queryByRole("link", { name: "Active, G-9" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: NavText.ShowDoneGoals }));
    expect(screen.getByRole("link", { name: "Active, G-9" })).toBeTruthy();
    expect(localStorage.getItem(NavStore.DoneGoals)).toBe("1");
    expect(screen.getByRole("button", { name: NavText.HideDoneGoals }).getAttribute("aria-expanded")).toBe("true");
  });

  it("the chevron after Tasks folds the panel, closed by default, and folding closes its +", () => {
    render(<Sidebar env={withLists()} />);
    expect(screen.queryByRole("link", { name: "Active, T-1" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: NavText.ShowPanel }));
    fireEvent.click(screen.getByRole("button", { name: NavText.ShowDoneTasks(1) }));
    expect(screen.getByRole("link", { name: "Active, T-7" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: NavText.HidePanel }));
    expect(localStorage.getItem(NavStore.TasksPanel)).toBe("0");
    expect(localStorage.getItem(NavStore.DoneTasks)).toBe("0");
    expect(screen.queryByRole("link", { name: "Active, T-1" })).toBeNull();
  });

  it("the current goal or task forces its list open", () => {
    localStorage.setItem(NavStore.DoneGoals, "0");
    render(<Sidebar env={withLists({ done: [item("G-9", { current: true })] }, { shown: [item("T-1", { href: "/task?k=a%2FT-1", current: true })] })} />);
    expect(screen.getByRole("link", { name: "Active, G-9" }).getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("link", { name: "Active, T-1" }).getAttribute("aria-current")).toBe("page");
  });

  it("dragging the edge changes the width and saves the setting once", async () => {
    const post = vi.fn(async () => new Response(JSON.stringify({ ok: true }), { status: 200 }));
    vi.stubGlobal("fetch", post);
    const env = Fixture.tasks();
    Object.assign(env, { signed: true, csrf: "tok" });
    render(<Sidebar env={env} />);
    const edge = screen.getByRole("separator", { name: NavText.Resize });
    fireEvent.pointerDown(edge, { clientX: STEP_X, pointerId: 1 });
    fireEvent.pointerMove(edge, { clientX: STEP_X + 40, pointerId: 1 });
    fireEvent.pointerMove(edge, { clientX: STEP_X + 60, pointerId: 1 });
    fireEvent.pointerUp(edge, { clientX: STEP_X + 60, pointerId: 1 });
    expect(edge.getAttribute("aria-valuenow")).toBe(String(SidebarWidth.Default + 60));
    await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
    const [url, init] = post.mock.calls[0] as unknown as [string, RequestInit];
    const body = init.body as URLSearchParams;
    expect([url, body.get(ForkField.Key), body.get(ForkField.Value)]).toEqual([FORK_SETTINGS_PATH, FORK_SIDEBAR_WIDTH_KEY, String(SidebarWidth.Default + 60)]);
    expect(localStorage.getItem(WIDTH_STORAGE_KEY)).toBeNull();
  });

  it("a refused save keeps the width in this browser", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify({ status: 403, error: "forbidden" }), { status: 403 })));
    const env = Fixture.tasks();
    Object.assign(env, { signed: true, csrf: "tok" });
    render(<Sidebar env={env} />);
    fireEvent.doubleClick(screen.getByRole("separator", { name: NavText.Resize }));
    await waitFor(() => expect(localStorage.getItem(WIDTH_STORAGE_KEY)).toBe(String(SidebarWidth.Default)));
  });
});
