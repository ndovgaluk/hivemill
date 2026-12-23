package spend

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"factory/go/internal/tokens"
)

// The fork's per-request reader (HM-118, docs/fork-flow.md "Tokens and cost"): the requests SessionCosts sums, one by
// one with their price, so the flow diagram can charge each to the step it belongs to. It walks the same files as
// sessionCosts (a session's transcript, its subagent and Workflow agent transcripts), parses them with readFile and
// prices them with tokens.Cost, so the two readers cannot drift. Each file's requests are cached by its size and
// modification time.

// PricedRequest is one model request of a session and its cost at API prices; Priced is false when the model has no
// price (its cost is then 0, as Bucket.add counts it).
type PricedRequest struct {
	Request
	Cost   float64
	Priced bool
}

type forkFileSig struct {
	size int64
	mod  time.Time
}

type forkFileHit struct {
	sig  forkFileSig
	reqs []Request
}

// RequestCache holds each transcript's requests for as long as the file's size and modification time stay the same.
type RequestCache struct {
	mu        sync.Mutex
	files     map[string]forkFileHit
	FilesRead int // files parsed (not served from the cache), for tests and measurements
}

// DefaultRequests is the cache the obs server shares between requests.
var DefaultRequests = &RequestCache{}

// read is one file's requests, read again only when it changed. A file that cannot be read gives an error.
func (c *RequestCache) read(path string) ([]Request, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	sig := forkFileSig{st.Size(), st.ModTime()}
	c.mu.Lock()
	hit, ok := c.files[path]
	c.mu.Unlock()
	if ok && hit.sig == sig {
		return hit.reqs, nil
	}
	var reqs []Request
	// lenient like readFile (a cut last line is skipped), but a file that cannot be opened is an error
	if err := readFileContext(context.Background(), path, nil, func(r Request) { reqs = append(reqs, r) }, nil, map[string]bool{}, false); err != nil &&
		reqs == nil {
		return nil, err
	}
	c.mu.Lock()
	if c.files == nil {
		c.files = map[string]forkFileHit{}
	}
	c.files[path] = forkFileHit{sig, reqs}
	c.FilesRead++
	c.mu.Unlock()
	return reqs, nil
}

// SessionRequests is each given session's requests (subagent transcripts included, a request seen twice counted
// once, as sessionCosts does), in time order and priced. A session without a transcript is absent; one whose
// transcript cannot be read is in unreadable.
func (c *RequestCache) SessionRequests(root string, sessions []string) (out map[string][]PricedRequest, unreadable map[string]bool) {
	want := map[string]bool{}
	for _, s := range sessions {
		want[s] = true
	}
	out, unreadable = map[string][]PricedRequest{}, map[string]bool{}
	if len(want) == 0 {
		return out, unreadable
	}
	seen := map[string]bool{} // shared across the walk, as sessionCosts' non-strict read
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&fs.ModeSymlink != 0 || d.IsDir() || !isTranscript(path) {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		owner := transcriptStem(parts[len(parts)-1])
		if session, _, sub := subagentOf(parts); sub {
			owner = session
		}
		if !want[owner] {
			return nil
		}
		reqs, err := c.read(path)
		if err != nil {
			unreadable[owner] = true
			return nil
		}
		list := out[owner]
		if list == nil {
			list = []PricedRequest{}
		}
		for _, r := range reqs {
			if seen[r.Key] {
				continue
			}
			seen[r.Key] = true
			cost, ok := tokens.Cost(r.Model, r.Usage, r.Speed)
			r.Session = owner
			list = append(list, PricedRequest{Request: r, Cost: cost, Priced: ok})
		}
		out[owner] = list
		return nil
	})
	for _, list := range out {
		sort.SliceStable(list, func(i, j int) bool { return list[i].At.Before(list[j].At) })
	}
	return out, unreadable
}
