import { describe, expect, it } from "vitest";

import { THEME_STORAGE_KEY, THEMES, Theme, getTheme, setTheme } from "../theme.ts";

describe("setTheme", () => {
  it.each(THEMES)("puts exactly the %s class on the root element and stores it", (theme) => {
    const root = document.documentElement;
    setTheme(Theme.Light);
    setTheme(theme);
    for (const other of THEMES) expect(root.classList.contains(other)).toBe(other === theme);
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe(theme);
    expect(getTheme()).toBe(theme);
  });
});
