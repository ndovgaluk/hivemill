package hm

import (
	"encoding/json"
	"html"
	"net/http"
	"strings"
	"testing"
)

// TestForkFiltersMatchPage: derived.filters says what page.html draws for the same request: the block shown or not,
// every preset and the Reset link with the template's href, the hidden fields, the summary and the range note.
// forkFiltersMark is in page.html's filters block only (work.html draws a filters panel of its own).
const forkFiltersMark = `<label for="f-machine">`

func TestForkFiltersMatchPage(t *testing.T) {
	h := obsFixtureHandler(t)
	for _, route := range []string{"/spend?by=role&days=7&machine=box-a", "/flow", "/quality?from=2026-01-01&to=2026-01-31&sort=usd",
		"/tasks?days=7&status=open", "/now", "/board", "/goals", "/limits", "/machines", "/spend" + forkBadRange} {
		page := forkDo(t, h, http.MethodGet, route)
		body := page.Body.String()
		var env struct {
			Derived struct {
				Filters forkFiltersView `json:"filters"`
			} `json:"derived"`
		}
		if err := json.Unmarshal(forkDo(t, h, http.MethodGet, forkTwin(route)).Body.Bytes(), &env); err != nil {
			t.Fatalf("%s: %v", route, err)
		}
		f := env.Derived.Filters
		if drawn := strings.Contains(body, forkFiltersMark); drawn != f.Show {
			t.Errorf("%s: show %v, page draws it %v", route, f.Show, drawn)
			continue
		}
		if !f.Show {
			continue
		}
		has := func(what, s string) {
			t.Helper()
			if !strings.Contains(body, s) {
				t.Errorf("%s: %s %q not in the page", route, what, s)
			}
		}
		has("summary", ">"+html.EscapeString(f.Summary)+"</span></summary>")
		has("action", `action="`+html.EscapeString(f.Action)+`"`)
		for _, x := range f.Hidden {
			has("hidden field", `<input type="hidden" name="`+x.K+`" value="`+html.EscapeString(x.V)+`">`)
		}
		for _, p := range f.Presets {
			has("preset", `<a href="`+html.EscapeString(p.Href)+`"`)
			if p.Current {
				has("current preset", `<a href="`+html.EscapeString(p.Href)+`" aria-current="true">`)
			}
		}
		if f.Reset != "" {
			has("reset", `<a href="`+html.EscapeString(f.Reset)+`">Reset</a>`)
		} else if strings.Contains(body, ">Reset</a>") {
			t.Errorf("%s: the page draws Reset, derived has none", route)
		}
		if f.RangeNote != "" {
			has("range note", `<p class="range-note">`+html.EscapeString(f.RangeNote)+`</p>`)
		} else if strings.Contains(body, `class="range-note"`) {
			t.Errorf("%s: the page draws a range note, derived has none", route)
		}
		if f.RangeErr != "" {
			has("range error", html.EscapeString(f.RangeErr))
		}
	}
}
