import { act, render, renderHook, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { PAGE_API, REFRESH_MS } from "../constants.ts";
import { AppShell } from "../layout/AppShell.tsx";
import { useLiveRefetch } from "../layout/useLiveRefetch.ts";
import { BoardText } from "../screens/overview/text.ts";
import { jsonResponse } from "./envelope.ts";
import { Fixture } from "./screens/fixtures.ts";

const VISIBILITY = { Visible: "visible", Hidden: "hidden" } as const;
function visibility(v: string) {
  Object.defineProperty(document, "visibilityState", { configurable: true, get: () => v });
}

beforeEach(() => vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] }));
afterEach(() => {
  vi.useRealTimers();
  visibility(VISIBILITY.Visible);
  history.replaceState(null, "", "/");
});

describe("useLiveRefetch", () => {
  it("refetches every REFRESH_MS while the tab is visible", () => {
    const f = vi.fn();
    renderHook(() => useLiveRefetch(true, f));
    vi.advanceTimersByTime(REFRESH_MS * 2);
    expect(f).toHaveBeenCalledTimes(2);
  });

  it("does not run while the tab is hidden", () => {
    visibility(VISIBILITY.Hidden);
    const f = vi.fn();
    renderHook(() => useLiveRefetch(true, f));
    vi.advanceTimersByTime(REFRESH_MS * 3);
    expect(f).not.toHaveBeenCalled();
  });

  it("does not run while the user types in a field", () => {
    const input = document.createElement("input");
    document.body.append(input);
    input.focus();
    const f = vi.fn();
    renderHook(() => useLiveRefetch(true, f));
    vi.advanceTimersByTime(REFRESH_MS);
    expect(f).not.toHaveBeenCalled();
    input.remove();
  });

  it("does not run when the screen is not a live one", () => {
    const f = vi.fn();
    renderHook(() => useLiveRefetch(false, f));
    vi.advanceTimersByTime(REFRESH_MS * 2);
    expect(f).not.toHaveBeenCalled();
  });
});

describe("the shell's refetch", () => {
  it("drops refresh=1, keeps an open disclosure open and leaves focus where it is", async () => {
    history.replaceState(null, "", "/board?refresh=1");
    const fetchImpl = vi.fn(async () => jsonResponse(Fixture.board()));
    render(<AppShell fetchImpl={fetchImpl} />);
    const fold = (await screen.findByText(BoardText.EmptyStages(1))).closest("details")!;
    fold.open = true;
    const link = screen.getByRole("link", { name: BoardText.ShowAll });
    link.focus();
    // React sets the interval in an effect after the commit findByText saw; vi.waitFor polls on real timers, so it adds none
    await vi.waitFor(() => expect(vi.getTimerCount()).toBe(1));
    act(() => vi.advanceTimersByTime(REFRESH_MS));
    await waitFor(() => expect(fetchImpl).toHaveBeenCalledTimes(2));
    expect(fetchImpl.mock.calls.map((c) => (c as unknown[])[0])).toEqual([PAGE_API + "/board?refresh=1", PAGE_API + "/board"]);
    await waitFor(() => expect(screen.getByText(BoardText.EmptyStages(1)).closest("details")!.open).toBe(true));
    expect(document.activeElement).toBe(screen.getByRole("link", { name: BoardText.ShowAll }));
  });
});
