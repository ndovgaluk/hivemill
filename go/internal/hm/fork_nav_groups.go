package hm

import (
	"net/url"
	"slices"
	"strings"
)

// The sidebar's three headed groups (HM-155), as main's web/html.py GROUPS: built from upstream's own PrimaryNav and
// SectionNav, so a section upstream adds shows up in the group of its upstream item without a fork change. The fork
// only orders the known items, moves Machines to System and calls Home "Overview", as the Python line did.

const (
	NavGroupWork     = "Work"
	NavGroupInsights = "Insights"
	NavGroupSystem   = "System"

	NavKeyHome      = "home"
	NavKeyGoals     = "goals"
	NavKeyTasks     = "tasks"
	NavKeyBoard     = "board"
	NavKeyFlow      = "flow"
	NavKeyQuality   = "quality"
	NavKeySpend     = "spend"
	NavKeyChangelog = "changelog"
	NavKeyMachines  = "machines"
	NavKeySettings  = "settings"

	navHomeLabel   = "Overview"
	navViewQuery   = "view" // Investigate and Full history are views of Tasks, not items of their own
	navTaskPath    = "task"
	navCurrentPage = "page"
)

// navPlace is where a known item sits: its group, in this order.
var navPlace = []struct{ key, group string }{
	{NavKeyHome, NavGroupWork}, {NavKeyGoals, NavGroupWork}, {NavKeyTasks, NavGroupWork}, {NavKeyBoard, NavGroupWork},
	{NavKeyFlow, NavGroupInsights}, {NavKeyQuality, NavGroupInsights}, {NavKeySpend, NavGroupInsights}, {NavKeyChangelog, NavGroupInsights},
	{NavKeyMachines, NavGroupSystem}, {NavKeySettings, NavGroupSystem},
}

// navOfUpstream is the group of an unknown item, by the label of the upstream item it came from.
var navOfUpstream = map[string]string{"Home": NavGroupWork, "Work": NavGroupWork, "Insights": NavGroupInsights, "Settings": NavGroupSystem}

type forkNavLink struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Href    string `json:"href"`
	Current bool   `json:"current,omitempty"`
}

type forkNavSection struct {
	Name  string        `json:"name"`
	Items []forkNavLink `json:"items"`
}

// navKeyOf is an item's key: the first segment of its address ("" is home).
func navKeyOf(href string) (string, bool) {
	u, err := url.Parse(href)
	if err != nil || u.Query().Has(navViewQuery) {
		return "", false
	}
	seg, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	switch seg {
	case "":
		return NavKeyHome, true
	case navTaskPath:
		return "", false
	}
	return seg, true
}

// forkNavGroups is nav.groups of page p; nil on the all-factories scope, which keeps upstream's navigation.
func forkNavGroups(p *obsPage) []forkNavSection {
	if p.FleetScope() {
		return nil
	}
	type item struct {
		link  forkNavLink
		group string
	}
	var items []item
	seen := map[string]bool{}
	add := func(l obsNavItem, from string, current bool) {
		key, ok := navKeyOf(l.Href)
		if !ok || seen[key] {
			return
		}
		seen[key] = true
		if key == NavKeyHome {
			l.Label = navHomeLabel
		}
		items = append(items, item{forkNavLink{Key: key, Label: l.Label, Href: l.Href, Current: current}, navOfUpstream[from]})
	}
	for _, top := range p.PrimaryNav() {
		key, ok := navKeyOf(top.Href)
		if !ok {
			continue
		}
		// a copy of the page that stands on this item's section lists that section's links (upstream's SectionNav)
		q := *p
		q.Section, q.Kind, q.path, q.NotFound, q.LoadErr, q.Task, q.Investigation, q.GoalPg = key, key, "/"+key, "", "", nil, nil, nil
		subs := q.SectionNav()
		if len(subs) == 0 {
			add(top, top.Label, top.Current == navCurrentPage)
			continue
		}
		for _, sub := range subs {
			k, _ := navKeyOf(sub.Href)
			add(sub, top.Label, p.Current(k))
		}
	}
	rank := func(key string) int {
		if i := slices.IndexFunc(navPlace, func(n struct{ key, group string }) bool { return n.key == key }); i >= 0 {
			return i
		}
		return len(navPlace)
	}
	slices.SortStableFunc(items, func(a, b item) int { return rank(a.link.Key) - rank(b.link.Key) })
	var out []forkNavSection
	for _, it := range items {
		if i := slices.IndexFunc(navPlace, func(n struct{ key, group string }) bool { return n.key == it.link.Key }); i >= 0 {
			it.group = navPlace[i].group
		}
		j := slices.IndexFunc(out, func(s forkNavSection) bool { return s.Name == it.group })
		if j < 0 {
			out = append(out, forkNavSection{Name: it.group})
			j = len(out) - 1
		}
		out[j].Items = append(out[j].Items, it.link)
	}
	return out
}
