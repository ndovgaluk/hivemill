/** Colour themes of the console: a class of the same name on the root element (Taskosaur's theme.css). */
export const Theme = { Light: "light", Dark: "dark", Gray: "gray" } as const;
export type ThemeName = (typeof Theme)[keyof typeof Theme];

export const THEMES: readonly ThemeName[] = Object.values(Theme);
export const THEME_STORAGE_KEY = "hivemill-fork-theme";
/** Without a setting or a stored choice (the all-factories scope, the first paint): gray, the fork_theme default. */
export const DEFAULT_THEME: ThemeName = Theme.Gray;

export function isTheme(value: string | null): value is ThemeName {
  return value !== null && (THEMES as readonly string[]).includes(value);
}

function stored(): string | null {
  try {
    return localStorage.getItem(THEME_STORAGE_KEY);
  } catch {
    return null; // storage refused (private mode, policy): fall back to the default
  }
}

/** The stored theme, else the default. The page's fork_theme setting then wins (AppShell). */
export function getTheme(): ThemeName {
  const saved = stored();
  if (isTheme(saved)) return saved;
  return DEFAULT_THEME;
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
