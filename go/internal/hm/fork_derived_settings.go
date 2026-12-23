package hm

import "strings"

// derived.settings: what settings.html and its sub-templates (settings_agents, settings_sys, settings_more, models)
// compute from template methods: the tabs with their links, the hidden reading context of the search forms, every
// form action through Navigation.Q, the per-row links through SettingsQ, and the models and MCP helper words.
const (
	forkDerivedSettings = "settings"

	forkSetPath         = "/settings/"
	forkSetSearch       = "/settings/search"
	forkSetLogout       = "/settings/logout"
	forkSetSession      = "/settings/agents/session"
	forkSetTabSkills    = "skills"
	forkSetUsagePath    = "/limits"
	forkSetTasksPath    = "/tasks"
	forkSetAgentsPath   = "/settings/agents"
	forkSetSkillsPath   = "/settings/skills"
	forkSetActLimits    = "limits"
	forkSetActProjects  = "projects"
	forkSetActAgents    = "agents"
	forkSetActSession   = "agents_session"
	forkSetActReview    = "review"
	forkSetActMachines  = "machines"
	forkSetActGuard     = "guardrails"
	forkSetActKeys      = "keys"
	forkSetActNotify    = "notifications"
	forkSetActLogout    = "logout"
	forkSetActSet       = "set"        // HM-165: any one key
	forkSetActReset     = "reset"      // HM-166: one key back to its default
	forkSetActFileSet   = "file_set"   // HM-173: the Files tab
	forkSetActFileReset = "file_reset" // HM-173
	forkSetActUsers     = "users"      // HM-181
	forkSetActAccount   = "account"    // HM-181
	forkSetUsage        = "usage"
	forkSetTasks        = "tasks"
	forkSetAllLabel     = "Settings" // settings.html: the categories summary on the search page
)

type forkSetTab struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Href    string `json:"href"`
	Current bool   `json:"current"`
}

// forkSetModelRow is a models row's cells that call methods: the tokens and the cost words (Calculating… while the
// transcripts are read) and per role its link.
type forkSetModelRow struct {
	Tokens    string   `json:"tokens"`
	Cost      string   `json:"cost"`
	RoleHrefs []string `json:"role_hrefs"`
}

type forkSetMCPServer struct {
	Env     string `json:"env"`
	Headers string `json:"headers"`
	Args    string `json:"args"`
}

type forkSettingsView struct {
	Tabs         []forkSetTab       `json:"tabs"`
	TabLabel     string             `json:"tab_label"` // the categories summary: "Settings" on search, else the tab's label
	Context      []hiddenField      `json:"context"`   // SettingsContext: the search forms' hidden fields
	SearchAction string             `json:"search_action"`
	Actions      map[string]string  `json:"actions"`      // form actions, by forkSetAct*
	Links        map[string]string  `json:"links"`        // $.Q links: usage, agents, tasks, skills
	EditorHrefs  [][]string         `json:"editor_hrefs"` // limits: per group, per row, SettingsQ of EditorLink ("" without)
	HitHrefs     []string           `json:"hit_hrefs"`    // search: per hit
	Index        []forkSetHit       `json:"index"`        // the live search on every tab: the whole settings index
	Models       []forkSetModelRow  `json:"models"`
	MCP          []forkSetMCPServer `json:"mcp"`
}

// forkSetHit is one entry of the settings index for the live search: the page path, the anchor on that page, the
// setting's key ("" for a section) and the text searchSettings matches against (lower case).
type forkSetHit struct {
	Path   string `json:"path"`
	Anchor string `json:"anchor"`
	Key    string `json:"key"`
	Text   string `json:"text"`
}

// forkSetIndex is settingsIndex for the browser; Text is built as searchSettings builds it, so both match alike.
func forkSetIndex() []forkSetHit {
	out := []forkSetHit{}
	for _, h := range settingsIndex() {
		path, anchor, _ := strings.Cut(h.Href, "#")
		out = append(out, forkSetHit{Path: path, Anchor: anchor, Key: h.Key, Text: strings.ToLower(strings.Join(
			[]string{h.Key, strings.ReplaceAll(h.Key, "_", " "), h.Label, h.Help, h.Section, h.Page}, " "))})
	}
	return out
}

func forkSettingsDerived(p *obsPage) forkSettingsView {
	c := p.Console
	v := forkSettingsView{Tabs: []forkSetTab{}, Context: []hiddenField{}, SearchAction: forkSetSearch,
		Actions: map[string]string{}, Links: map[string]string{}, EditorHrefs: [][]string{}, HitHrefs: []string{}, Index: forkSetIndex(),
		Models: []forkSetModelRow{}, MCP: []forkSetMCPServer{}}
	v.TabLabel = forkSetAllLabel
	tabs := append(c.Tabs(), [2]string{forkSettingsTab, forkSettingsLabel}, [2]string{forkFilesTab, forkFilesLabel}, [2]string{forkBuiltinTab, forkBuiltinLabel})
	if forkIsSuper(c.Me) { // HM-181: only a super admin sees and posts the users page
		tabs = append(tabs, [2]string{forkUsersTab, forkUsersLabel})
		v.Actions[forkSetActUsers] = c.Navigation.Q(forkUsersPath)
	}
	if c.Me != nil && !c.Me.Link {
		v.Actions[forkSetActAccount] = c.Navigation.Q(forkAccountPath)
	}
	for _, t := range tabs {
		cur := t[0] == c.Tab
		v.Tabs = append(v.Tabs, forkSetTab{ID: t[0], Label: t[1], Href: p.Q(forkSetPath + t[0]), Current: cur})
		if cur {
			v.TabLabel = t[1]
		}
	}
	v.Context = append(v.Context, p.SettingsContext()...)
	for key, target := range map[string]string{forkSetActLimits: forkSetPath + forkSetActLimits,
		forkSetActProjects: forkSetPath + forkSetActProjects, forkSetActAgents: forkSetAgentsPath, forkSetActSession: forkSetSession,
		forkSetActReview: forkSetPath + forkSetActReview, forkSetActMachines: forkSetPath + forkSetActMachines,
		forkSetActGuard: forkSetPath + forkSetActGuard, forkSetActKeys: forkSetPath + forkSetActKeys,
		forkSetActNotify: forkSetPath + forkSetActNotify, forkSetActLogout: forkSetLogout, forkSettingsTab: forkSettingsPath,
		forkSetActSet: forkSetAnyPath, forkSetActReset: forkResetPath, forkSetActFileSet: forkFilesSetPath, forkSetActFileReset: forkFilesResetPath} {
		v.Actions[key] = c.Navigation.Q(target)
	}
	v.Links[forkSetUsage] = p.Q(forkSetUsagePath)
	v.Links[forkSetActAgents] = p.Q(forkSetAgentsPath)
	v.Links[forkSetTasks] = p.Q(forkSetTasksPath)
	v.Links[forkSetTabSkills] = p.Q(forkSetSkillsPath)
	for _, g := range c.Groups {
		hrefs := []string{}
		for _, r := range g.Rows {
			h := ""
			if r.EditorLink != "" {
				h = p.SettingsQ(r.EditorLink)
			}
			hrefs = append(hrefs, h)
		}
		v.EditorHrefs = append(v.EditorHrefs, hrefs)
	}
	if c.Search != nil {
		for _, h := range c.Search.Hits {
			v.HitHrefs = append(v.HitHrefs, p.SettingsQ(h.Href))
		}
	}
	if m := c.Models; m != nil {
		for _, r := range m.Rows {
			row := forkSetModelRow{Tokens: m.UsageRead.Tokens(r.Tokens()), Cost: r.Cost(), RoleHrefs: []string{}}
			if m.UsageRead.Pending() {
				row.Cost = m.UsageRead.Waiting()
			}
			for _, role := range r.Roles {
				row.RoleHrefs = append(row.RoleHrefs, p.SettingsQ(role.Href))
			}
			v.Models = append(v.Models, row)
		}
	}
	if c.MCP != nil {
		for _, s := range c.MCP.Servers {
			v.MCP = append(v.MCP, forkSetMCPServer{Env: s.Names(s.EnvNames), Headers: s.Names(s.HeaderNames), Args: s.ArgsText()})
		}
	}
	return v
}
