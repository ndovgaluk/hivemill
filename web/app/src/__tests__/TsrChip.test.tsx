import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { COPIED_MS } from "../components/pieces.tsx";
import { TableText } from "../components/text.ts";
import { TsrChip } from "../components/TsrChip.tsx";

const KEY = "DEV-12";
const WEB = "https://tsr.example.com";
const copyName = `${TableText.Copy} ${KEY}`;

function setClipboard(v: unknown) {
  Object.defineProperty(navigator, "clipboard", { value: v, configurable: true });
}

afterEach(() => {
  vi.useRealTimers();
  setClipboard(undefined);
});

describe("TsrChip", () => {
  it("with a web address the chip is a link to address + /tasks/ + key, opens a new tab, rel noopener noreferrer", () => {
    render(<TsrChip k={KEY} webUrl={WEB} />);
    const a = screen.getByRole("link", { name: KEY });
    expect(a.getAttribute("href")).toBe(`${WEB}/tasks/${KEY}`);
    expect(a.getAttribute("target")).toBe("_blank");
    expect(a.getAttribute("rel")).toBe("noopener noreferrer");
  });

  it("the key is URL-encoded in the link", () => {
    render(<TsrChip k="A B/1" webUrl={WEB} />);
    expect(screen.getByRole("link").getAttribute("href")).toBe(`${WEB}/tasks/A%20B%2F1`);
  });

  it("without a web address the chip is plain text", () => {
    render(<TsrChip k={KEY} webUrl="javascript:alert(1)" />);
    expect(screen.queryByRole("link")).toBeNull();
    expect(screen.getByText(KEY)).toBeTruthy();
  });

  it("copy button writes the key to the clipboard and shows a check mark, back to the icon after 1.5 s", async () => {
    vi.useFakeTimers();
    const writeText = vi.fn(() => Promise.resolve());
    setClipboard({ writeText });
    render(<TsrChip k={KEY} webUrl={WEB} />);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: copyName }));
    });
    expect(writeText).toHaveBeenCalledWith(KEY);
    expect(screen.getByLabelText(TableText.Copied)).toBeTruthy();
    act(() => vi.advanceTimersByTime(COPIED_MS));
    expect(screen.queryByLabelText(TableText.Copied)).toBeNull();
  });

  it("copy falls back when the Clipboard API is missing", async () => {
    setClipboard(undefined);
    const exec = vi.fn(() => true);
    Object.defineProperty(document, "execCommand", { value: exec, configurable: true });
    render(<TsrChip k={KEY} />);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: copyName }));
    });
    expect(exec).toHaveBeenCalledWith("copy");
    expect(screen.getByLabelText(TableText.Copied)).toBeTruthy();
  });

  it("the copy button has an accessible name with the key", () => {
    render(<TsrChip k={KEY} />);
    expect(screen.getByRole("button", { name: copyName })).toBeTruthy();
  });
});
