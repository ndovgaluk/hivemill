package hm

import "strconv"

// The console's look as factory settings (HM-155): the sidebar's width and the colour theme, chosen in Settings, Fork
// and carried to every page in nav.width and nav.theme.

const (
	ForkSidebarWidthKey = "fork_sidebar_width"
	ForkThemeKey        = "fork_theme"
	ForkSidebarMin      = 200
	ForkSidebarMax      = 480
	ForkSidebarDefault  = 240
	// the theme names of web/app/src/theme.ts; gray is the default (owner, 2026-12-22: "Current dark is too dark")
	ForkThemeLight = "light"
	ForkThemeDark  = "dark"
	ForkThemeGray  = "gray"
)

func init() {
	Defaults[ForkSidebarWidthKey] = strconv.Itoa(ForkSidebarDefault)
	Defaults[ForkThemeKey] = ForkThemeGray
	ForkRegisterSetting(ForkSetting{Key: ForkSidebarWidthKey, Group: forkGroupConsole, Label: "Sidebar width (pixels)",
		Help: "The width of the console's left sidebar; dragging its right edge saves it here.",
		Kind: ForkInt, Min: ForkSidebarMin, Max: ForkSidebarMax})
	ForkRegisterSetting(ForkSetting{Key: ForkThemeKey, Group: forkGroupConsole, Label: "Theme",
		Help: "The console's colours, for every browser that opens it.",
		Kind: ForkChoice, Options: []ForkOption{{ForkThemeLight, "Light"}, {ForkThemeDark, "Dark"}, {ForkThemeGray, "Gray"}}})
}

// forkConsolePrefs is nav.width and nav.theme: the stored values, a width that does not parse reads as the default.
func forkConsolePrefs(st Store) (int, string) {
	w, err := strconv.Atoi(st.Cfg(ForkSidebarWidthKey))
	if err != nil || w < ForkSidebarMin || w > ForkSidebarMax {
		w = ForkSidebarDefault
	}
	return w, st.Cfg(ForkThemeKey)
}
