import { fireEvent, render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";

import type { NavListItem, NavLists } from "../api.ts";
import { NavStore, NavText, SidebarLists } from "../layout/SidebarLists.tsx";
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

function lists(over: Partial<NavLists["goals"]> = {}, tasks: Partial<NavLists["tasks"]> = {}): NavLists {
  return {
    goals: { shown: [item("G-1")], more: 0, more_label: "more active", more_href: "/goals", done: [item("G-9")], stopped: [item("G-8")], ...over },
    tasks: { shown: [item("T-1", { href: "/task?k=a%2FT-1", goal: "G-1" })], more: 2, more_label: "more in work", more_href: "/tasks", done: [], ...tasks },
  };
}

describe("sidebar lists", () => {
  beforeEach(() => localStorage.clear());

  it("lists the server's entries under their names", () => {
    render(<SidebarLists lists={Fixture.tasks().nav.lists!} />);
    const goals = screen.getByRole("region", { name: NavText.Goals });
    expect((within(goals).getByRole("link", { name: "Active, G-1, Sign-in page, 0 of 6 tasks done" }))?.getAttribute("href")).toBe("/goal?g=G-1");
    expect((screen.getByRole("link", { name: "In CI, T-2, goal G-1" }))?.getAttribute("href")).toBe("/task?k=box-a%2FT-2");
  });

  it("finished goals sit behind a closed + while some are active; the choice is kept", () => {
    render(<SidebarLists lists={lists()} />);
    const plus = screen.getByLabelText(NavText.ShowDoneGoals);
    expect((plus.closest("details"))?.hasAttribute("open")).toBe(false);
    plus.closest("details")!.open = true;
    fireEvent(plus.closest("details")!, new Event("toggle"));
    expect(localStorage.getItem(NavStore.DoneGoals)).toBe("1");
    expect(screen.getByLabelText(NavText.HideDoneGoals)).toBeTruthy();
  });

  it("the + is open when nothing is active or the current goal is inside", () => {
    const { unmount } = render(<SidebarLists lists={lists({ shown: [] })} />);
    expect((screen.getByLabelText(NavText.HideDoneGoals).closest("details"))?.hasAttribute("open")).toBe(true);
    unmount();
    localStorage.setItem(NavStore.DoneGoals, "0");
    render(<SidebarLists lists={lists({ done: [item("G-9", { current: true })] })} />);
    const cur = screen.getByRole("link", { name: "Active, G-9" });
    expect((cur)?.getAttribute("aria-current")).toBe("page");
    expect((cur.closest("details"))?.hasAttribute("open")).toBe(true);
  });

  it("the tasks panel is closed by default and shows N more", () => {
    render(<SidebarLists lists={lists()} />);
    const panel = screen.getByLabelText(NavText.ShowPanel).closest("details")!;
    expect((panel)?.hasAttribute("open")).toBe(false);
    expect((within(panel).getByRole("link", { name: NavText.More(2, "more in work") }))?.getAttribute("href")).toBe("/tasks");
  });

  it("nothing to list draws no task panel", () => {
    render(<SidebarLists lists={lists({}, { shown: [], more: 0, done: [] })} />);
    expect(screen.queryByLabelText(NavText.ShowPanel)).toBeNull();
  });
});

describe("sidebar lists in the shell", () => {
  beforeEach(() => localStorage.clear());

  it("sit under the Work item", async () => {
    const { Sidebar } = await import("../layout/Sidebar.tsx");
    render(<Sidebar env={Fixture.tasks()} />);
    const work = screen.getByRole("link", { name: "Work" }).closest("li")!;
    expect(within(work).getByRole("region", { name: NavText.Goals })).toBeTruthy();
  });

  it("an envelope without lists draws none", async () => {
    const { Sidebar } = await import("../layout/Sidebar.tsx");
    const env = Fixture.tasks();
    delete env.nav.lists;
    render(<Sidebar env={env} />);
    expect(screen.queryByRole("region", { name: NavText.Goals })).toBeNull();
  });

  it("folding the tasks panel closes its + and stores both", () => {
    localStorage.setItem(NavStore.TasksPanel, "1");
    localStorage.setItem(NavStore.DoneTasks, "1");
    render(<SidebarLists lists={lists({}, { done: [item("T-7", { href: "/task?k=a%2FT-7" })] })} />);
    const panel = screen.getByLabelText(NavText.HidePanel).closest("details")!;
    expect(screen.getByLabelText(NavText.HideDoneTasks).closest("details")?.hasAttribute("open")).toBe(true);
    panel.open = false;
    fireEvent(panel, new Event("toggle"));
    expect(localStorage.getItem(NavStore.TasksPanel)).toBe("0");
    expect(localStorage.getItem(NavStore.DoneTasks)).toBe("0");
    expect(screen.getByLabelText(NavText.ShowDoneTasks(1)).closest("details")?.hasAttribute("open")).toBe(false);
  });
});
