package hm

import (
	"encoding/json"
	"html"
	"net/http"
	"strings"
	"testing"
)

// TestForkChartsMatchPage: each chart of derived (flow, spend, quality) is the chart barChart draws on the same page:
// the same number of days, every y tick label, every hover text, the peak label and the note under it.
func TestForkChartsMatchPage(t *testing.T) {
	h := obsFixtureHandler(t)
	srv := h.(*obsServer)
	srv.warmUsages() // spend draws no chart while the transcripts are still being read: wait for that read
	waitUsageRefresh(t, srv)
	charts := map[string][]string{"/flow": {"chart"}, "/spend": {"chart", "token_chart"}, "/quality": {"chart"}}
	for route := range charts {
		forkDo(t, h, http.MethodGet, route)
	}
	waitPollingReads(t, srv)
	waitUsageRefresh(t, srv)
	for route, keys := range charts {
		body := forkDo(t, h, http.MethodGet, route).Body.String()
		var env struct {
			Derived map[string]map[string]json.RawMessage `json:"derived"`
		}
		if err := json.Unmarshal(forkDo(t, h, http.MethodGet, forkTwin(route)).Body.Bytes(), &env); err != nil {
			t.Fatalf("%s: %v", route, err)
		}
		svgs := strings.Split(body, `<svg class="chart"`)[1:]
		if len(svgs) != len(keys) {
			t.Fatalf("%s: the page draws %d charts, want %d", route, len(svgs), len(keys))
		}
		for i, key := range keys {
			var c *forkChart
			if err := json.Unmarshal(env.Derived[strings.TrimPrefix(route, "/")][key], &c); err != nil || c == nil {
				t.Fatalf("%s %s: no chart in derived (%v)", route, key, err)
			}
			svg := svgs[i][:strings.Index(svgs[i], "</svg>")]
			if n := strings.Count(svg, `<g class="day">`); n != len(c.Days) {
				t.Errorf("%s %s: %d days in derived, the page draws %d", route, key, len(c.Days), n)
			}
			has := func(what, s string) {
				t.Helper()
				if !strings.Contains(svg, s) {
					t.Errorf("%s %s: %s %q not in the page's chart", route, key, what, s)
				}
			}
			for _, tk := range c.Ticks {
				has("tick", `text-anchor="end">`+html.EscapeString(tk.Label)+`</text>`)
			}
			labels := 0
			for _, d := range c.Days {
				if d.Label != "" {
					labels++
				}
			}
			if n := strings.Count(svg, `text-anchor="middle">`) - 1; n != labels { // the peak label is the other one
				t.Errorf("%s %s: %d date labels in derived, the page draws %d", route, key, labels, n)
			}
			for _, d := range c.Days {
				has("hover text", "<title>"+html.EscapeString(d.Tip)+"</title>")
				if d.Label != "" {
					has("date label", `text-anchor="middle">`+html.EscapeString(d.Label)+`</text>`)
				}
			}
			if !strings.HasSuffix(svg, html.EscapeString(c.PeakLabel)+"</text>") {
				t.Errorf("%s %s: the page's last label is not the peak %q", route, key, c.PeakLabel)
			}
			if c.Note != "" && !strings.Contains(body, `<p class="note">`+html.EscapeString(c.Note)+`</p>`) {
				t.Errorf("%s %s: note %q not on the page", route, key, c.Note)
			}
		}
	}
}
