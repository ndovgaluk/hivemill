/** Colour themes of the console: a class of the same name on the root element (Taskosaur's theme.css). */
export const Theme = { Light: "light", Dark: "dark", Gray: "gray" } as const;
export type ThemeName = (typeof Theme)[keyof typeof Theme];

export const THEMES: readonly ThemeName[] = Object.values(Theme);
export const THEME_STORAGE_KEY = "hivemill-fork-theme";
const DARK_QUERY = "(prefers-color-scheme: dark)";

function isTheme(value: string | null): value is ThemeName {
  return value !== null && (THEMES as readonly string[]).includes(value);
}

function stored(): string | null {
  try {
    return localStorage.getItem(THEME_STORAGE_KEY);
  } catch {
    return null; // storage refused (private mode, policy): fall back to the system
  }
}

/** The stored theme, else the operating system's preference. */
export function getTheme(): ThemeName {
  const saved = stored();
  if (isTheme(saved)) return saved;
  return typeof matchMedia === "function" && matchMedia(DARK_QUERY).matches ? Theme.Dark : Theme.Light;
}

/** Puts exactly this theme's class on the root element, without storing it (page start). */
export function applyTheme(theme: ThemeName, root: HTMLElement = document.documentElement): void {
  root.classList.remove(...THEMES);
  root.classList.add(theme);
}

/** Puts exactly this theme's class on the root element and stores it (the user's choice). */
export function setTheme(theme: ThemeName, root: HTMLElement = document.documentElement): void {
  applyTheme(theme, root);
  try {
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    // not stored: the class still applies for this page
  }
}
