package hm

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

// HM-155: the groups carry every upstream section, the fork's order, and exactly one current item; the all-factories
// scope keeps upstream's navigation.
func TestForkNavGroups(t *testing.T) {
	h := obsFixtureHandler(t)
	want := map[string][]string{
		NavGroupWork:     {NavKeyHome, NavKeyGoals, NavKeyTasks, NavKeyBoard},
		NavGroupInsights: {NavKeyFlow, NavKeyQuality, NavKeySpend, NavKeyChangelog},
		NavGroupSystem:   {NavKeyMachines, NavKeySettings},
	}
	for path, cur := range map[string]string{"/": NavKeyHome, "/tasks": NavKeyTasks, "/goals": NavKeyGoals, "/flow": NavKeyFlow,
		"/machines": NavKeyMachines, "/settings/limits": NavKeySettings, "/goal?g=G-002": NavKeyGoals} {
		w := forkBrowse(t, h, forkTwin(path), forkBrowserAccept)
		var env struct {
			Nav struct {
				Groups []forkNavSection `json:"groups"`
				Width  int              `json:"width"`
			} `json:"nav"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
			t.Fatalf("%s: %v %.200s", path, err, w.Body.String())
		}
		var names, current []string
		for _, g := range env.Nav.Groups {
			names = append(names, g.Name)
			var keys []string
			for _, it := range g.Items {
				keys = append(keys, it.Key)
				if it.Href == "" || it.Label == "" {
					t.Errorf("%s: item %+v", path, it)
				}
				if it.Current {
					current = append(current, it.Key)
				}
			}
			if !slices.Equal(keys, want[g.Name]) {
				t.Errorf("%s: %s has %v, want %v", path, g.Name, keys, want[g.Name])
			}
		}
		if !slices.Equal(names, []string{NavGroupWork, NavGroupInsights, NavGroupSystem}) || !slices.Equal(current, []string{cur}) {
			t.Errorf("%s: groups %v, current %v, want %s", path, names, current, cur)
		}
		if env.Nav.Width != ForkSidebarDefault {
			t.Errorf("%s: width %d", path, env.Nav.Width)
		}
	}
	if g := forkNavGroups(&obsPage{Kind: "hub", HubOnly: true}); g != nil {
		t.Errorf("all factories: %+v", g)
	}
}

// HM-155: the two console settings through the settings post: a good value is stored, a bad one is a 422.
func TestForkConsolePrefsPost(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	if w, theme := forkConsolePrefs(c.r.Store); w != ForkSidebarDefault || theme != ForkThemeGray {
		t.Errorf("defaults: %d %q, want %d gray", w, theme, ForkSidebarDefault)
	}
	for key, v := range map[string]string{ForkSidebarWidthKey: "199", ForkThemeKey: "purple"} {
		if w := c.post(forkSettingsPath, forkSetForm(sess, key, v), sess); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s=%s: %d, want 422", key, v, w.Code)
		}
	}
	for key, v := range map[string]string{ForkSidebarWidthKey: "480", ForkThemeKey: ForkThemeDark} {
		if w := c.post(forkSettingsPath, forkSetForm(sess, key, v), sess); w.Code >= http.StatusBadRequest || c.r.Store.Cfg(key) != v {
			t.Errorf("%s=%s: %d, stored %q", key, v, w.Code, c.r.Store.Cfg(key))
		}
	}
	if w, theme := forkConsolePrefs(c.r.Store); w != ForkSidebarMax || theme != ForkThemeDark {
		t.Errorf("prefs %d %q", w, theme)
	}
}
