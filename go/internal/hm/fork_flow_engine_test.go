package hm

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Story runs in the flow (HM-145). Ported from main's tests/test_web_flow_workflow.py; each test names its source.

const (
	flowEngTask     = "T-90"
	flowEngGoal     = "G-90"
	flowEngKey      = "box-a/" + flowEngTask
	flowEngStory    = "HM-1"
	flowEngBuilder  = "s-build"
	flowEngReviewer = "s-review"
	flowEngActor    = "engine"
	flowEngFixGH    = "flow-engine-simple-github.json"
	flowEngFixNone  = "flow-engine-huge-none.json"
)

type flowEngIncident struct{ child, kind, cause, summary string }

type flowEngChild struct {
	key, state string
	rounds     int
}

var flowEngChildren = []flowEngChild{{"HM-2", WorkflowChildReviewed, 1}, {"HM-3", WorkflowChildFixing, 2}}

func flowEngAt(minAgo int) string {
	return flowTestNow.Add(-time.Duration(minAgo) * time.Minute).Format(time.RFC3339)
}

// flowEngine is a runner whose task T-90 is an engine run's story task: the builder is live, one child reviewer ran.
func flowEngine(t *testing.T) (*Runner, *obsServer) {
	t.Helper()
	r, st := testRunner(t, "")
	emptyObsTranscripts(t, r)
	r.Log.Machine = "box-a"
	writeEvents(t, r.Log.Path,
		ev(flowEngAt(60), flowEvDispatched, flowEngTask, flowEngGoal, "www", "", "", nil),
		ev(flowEngAt(59), flowEvStarted, flowEngTask, flowEngGoal, "www", flowEngBuilder, flowRoleTask, nil),
		ev(flowEngAt(40), flowEvStarted, flowEngTask, flowEngGoal, "www", flowEngReviewer, WorkflowSessReview, nil),
		ev(flowEngAt(30), flowEvEnded, flowEngTask, flowEngGoal, "www", flowEngReviewer, WorkflowSessReview, nil))
	if err := st.Event(flowEngActor, WorkflowEventEntity, flowEngGoal, WorkflowEventChosen, WorkflowHuge); err != nil {
		t.Fatal(err)
	}
	h, err := r.ObsHandler()
	if err != nil {
		t.Fatal(err)
	}
	s := h.(*obsServer)
	s.now = func() time.Time { return flowTestNow }
	return r, s
}

// flowEngSeed writes workflow.db (as the engine's OpenState would) with one run of kind and ci and its children.
func flowEngSeed(t *testing.T, r *Runner, kind, ci string, version int, incidents ...flowEngIncident) string {
	t.Helper()
	path := filepath.Join(r.Env.StateDir(), WorkflowStateFile)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	at := flowEngAt(60)
	stmts := []struct {
		q    string
		args []any
	}{
		{WorkflowSchema, nil},
		{fmt.Sprintf("PRAGMA user_version=%d", version), nil},
		{"INSERT INTO runs(goal_id,story_key,workflow,task_id,state,created,updated,ci) VALUES(?,?,?,?,?,?,?,?)",
			[]any{flowEngGoal, flowEngStory, kind, flowEngTask, WorkflowRunBuilding, at, at, ci}},
		{"INSERT INTO run_stories VALUES(?,?,1)", []any{flowEngGoal, flowEngStory}},
	}
	for i, c := range flowEngChildren {
		stmts = append(stmts, struct {
			q    string
			args []any
		}{"INSERT INTO children(goal_id,story_key,child_key,position,state,rounds,updated) VALUES(?,?,?,?,?,?,?)",
			[]any{flowEngGoal, flowEngStory, c.key, i + 1, c.state, c.rounds, at}})
	}
	for i, x := range incidents {
		var child any
		if x.child != "" {
			child = x.child
		}
		stmts = append(stmts, struct {
			q    string
			args []any
		}{"INSERT INTO incidents(goal_id,child_key,kind,cause,actor,summary,detail,created) VALUES(?,?,?,?,?,?,'',?)",
			[]any{flowEngGoal, child, x.kind, x.cause, flowEngActor, x.summary, flowEngAt(20 - i)}})
	}
	for _, s := range stmts {
		if _, err := db.Exec(s.q, s.args...); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func flowEngIDs(f *ForkFlow) []string {
	ids := make([]string, len(f.Nodes))
	for i, n := range f.Nodes {
		ids[i] = n.ID
	}
	return ids
}

func flowEngGoalOf(t *testing.T, s *obsServer) *ForkFlow {
	t.Helper()
	g, code, msg := s.ForkFlowGoal(flowEngGoal, flowTestNow)
	if g == nil {
		t.Fatalf("goal: %d %s", code, msg)
	}
	return g
}

// test_a_goal_without_workflow_db_keeps_the_old_diagram_and_creates_no_file
func TestForkFlowEngineNoFileIsTheRunnerDiagram(t *testing.T) {
	r, s := flowEngine(t)
	f := flowTaskOf(t, s, flowEngKey)
	if f.Workflow.Kind != ForkFlowKindRunner || f.Workflow.Note != nil || len(f.Children) != 0 {
		t.Fatalf("workflow %+v children %v", f.Workflow, f.Children)
	}
	if ids := flowEngIDs(f); !slices.Contains(ids, FlowNodeSession) || slices.Contains(ids, FlowNodeBuilder) {
		t.Errorf("boxes: %v, want the runner's", ids)
	}
	if _, err := os.Stat(filepath.Join(r.Env.StateDir(), WorkflowStateFile)); !os.IsNotExist(err) {
		t.Fatalf("workflow.db was created: %v", err)
	}
}

// test_a_goal_that_is_not_a_run_is_old
func TestForkFlowEngineAnotherGoalIsTheRunnerDiagram(t *testing.T) {
	r, s := flowFixture(t)
	flowEngSeed(t, r, WorkflowHuge, WorkflowCINone, WorkflowStateVersion)
	if k := flowTaskOf(t, s, flowTestRunning).Workflow.Kind; k != ForkFlowKindRunner {
		t.Fatalf("kind %s", k)
	}
}

// test_an_unknown_workflow_db_version_is_old_with_the_reason
func TestForkFlowEngineUnknownVersionIsTheRunnerDiagramWithTheReason(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowHuge, WorkflowCINone, 9)
	for _, f := range []*ForkFlow{flowTaskOf(t, s, flowEngKey), flowEngGoalOf(t, s)} {
		if f.Workflow.Kind != ForkFlowKindRunner || f.Workflow.Note == nil || !strings.Contains(*f.Workflow.Note, "user_version 9") {
			t.Fatalf("workflow %+v", f.Workflow)
		}
	}
}

// the unreadable-file fallback (main's NOTE_UNREADABLE): a file that is no database
func TestForkFlowEngineUnreadableFileIsTheRunnerDiagramWithANote(t *testing.T) {
	r, s := flowEngine(t)
	path := filepath.Join(r.Env.StateDir(), WorkflowStateFile)
	if err := os.WriteFile(path, []byte("not a database, longer than a header line of sixteen bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := flowTaskOf(t, s, flowEngKey)
	if f.Workflow.Kind != ForkFlowKindRunner || f.Workflow.Note == nil || !strings.HasPrefix(*f.Workflow.Note, flowNoteDBUnreadable) {
		t.Fatalf("workflow %+v", f.Workflow)
	}
}

// test_huge_with_ci_none
func TestForkFlowEngineHugeWithCINone(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowHuge, WorkflowCINone, WorkflowStateVersion, // the incidents are for the React fixture
		flowEngIncident{"HM-3", WorkflowKindRejection, "changes-requested", "the queue test does not cover a restart"},
		flowEngIncident{"", WorkflowKindWarning, "land-refused", "the checkout has uncommitted changes"})
	f := flowEngGoalOf(t, s)
	want := []string{FlowNodeBoss, FlowNodeEngine, FlowNodeArchitect, FlowNodeBuilder, FlowNodeChildReview, FlowNodeBranchQA,
		FlowNodeMergeQueue, FlowNodeLand, FlowNodeDone, FlowNodeWait}
	if ids := flowEngIDs(f); !slices.Equal(ids, want) {
		t.Fatalf("boxes %v, want %v", ids, want)
	}
	for _, id := range []string{FlowNodeArchitect, FlowNodeBranchQA, FlowNodeMergeQueue} {
		if n := flowNode(f, id); !n.Planned || len(n.Agents) != 0 || n.State != FlowStateIdle {
			t.Errorf("%s: %+v, want planned with no sessions", id, n)
		}
	}
	if n := flowNode(f, FlowNodeLand); n.Note == nil || *n.Note != flowNoteNoTests {
		t.Errorf("land note %v", n.Note)
	}
	w := f.Workflow
	if w.Kind != WorkflowHuge || *w.Origin != flowOriginChosen || *w.CI != WorkflowCINone || *w.CIText != ForkFlowCIText[WorkflowCINone] ||
		*w.State != WorkflowRunBuilding || *w.Story != flowEngStory || w.Note != nil {
		t.Errorf("workflow %+v", w)
	}
	if e := flowEdge(f, FlowEdgeNonConvergence); !e.Planned || !e.Pending {
		t.Errorf("non-convergence: %+v, want planned and pending", e)
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	flowSaveFixture(t, flowEngFixNone, b)
}

// test_the_agents_feed_builder_and_child_reviewer
func TestForkFlowEngineAgentsFeedBuilderAndChildReviewer(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowSimple, WorkflowCILocal, WorkflowStateVersion)
	f := flowEngGoalOf(t, s)
	b, c, e := flowNode(f, FlowNodeBuilder), flowNode(f, FlowNodeChildReview), flowNode(f, FlowNodeEngine)
	if len(b.Agents) != 1 || b.Agents[0].Name != flowEngBuilder || b.State != FlowStateLive {
		t.Errorf("builder %+v", b)
	}
	if len(c.Agents) != 1 || c.Agents[0].Name != flowEngReviewer || c.State != FlowStateFail { // HM-3 is back with the builder
		t.Errorf("child reviewer %+v", c)
	}
	if c.Note == nil || *c.Note != "1 of 2 reviewed, 3 fix rounds" {
		t.Errorf("child reviewer note %v", c.Note)
	}
	if e.State != FlowStateLive || e.Note == nil || *e.Note != flowNoteRun+WorkflowRunBuilding {
		t.Errorf("engine %+v", e)
	}
	if flowLaneSpans(f, FlowNodeChildReview) != 1 || flowLaneSpans(f, FlowNodeBuilder) == 0 {
		t.Errorf("lanes %+v", f.Lanes)
	}
}

// test_ci_github_ends_with_pull_request_gate_judge_merged (on the Go runner: upstream's gate, CI and judge, HM-141)
func TestForkFlowEngineGitHubEndsWithPullRequestGateCIJudgeMerged(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowSimple, WorkflowCIGitHub, WorkflowStateVersion)
	f := flowTaskOf(t, s, flowEngKey)
	ids := flowEngIDs(f)
	want := []string{FlowNodePR, FlowNodeGate, FlowNodeCI, FlowNodeJudge, FlowNodeMerged, FlowNodeDone, FlowNodeWait}
	if !slices.Equal(ids[len(ids)-len(want):], want) || slices.Contains(ids, FlowNodeArchitect) {
		t.Fatalf("boxes %v", ids)
	}
	var lanes []string
	for _, l := range f.Lanes {
		lanes = append(lanes, l.ID)
	}
	if w := []string{FlowNodeBoss, FlowNodeEngine, FlowNodeBuilder, FlowNodeChildReview, FlowNodeGate, FlowNodeCI, FlowNodeJudge, FlowNodeWait}; !slices.Equal(lanes, w) {
		t.Errorf("lanes %v, want %v", lanes, w)
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	flowSaveFixture(t, flowEngFixGH, b)
}

// test_ci_local_ends_with_affected_tests_and_land
func TestForkFlowEngineLocalEndsWithTestsAndLand(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowMedium, WorkflowCILocal, WorkflowStateVersion)
	ids := flowEngIDs(flowEngGoalOf(t, s))
	if !slices.Equal(ids[len(ids)-4:], []string{FlowNodeTests, FlowNodeLand, FlowNodeDone, FlowNodeWait}) ||
		!slices.Contains(ids, FlowNodeArchitect) || slices.Contains(ids, FlowNodeBranchQA) {
		t.Fatalf("boxes %v", ids)
	}
}

// test_children_are_listed_with_state_and_rounds
func TestForkFlowEngineChildrenAreListed(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowHuge, WorkflowCINone, WorkflowStateVersion)
	f := flowEngGoalOf(t, s)
	if len(f.Children) != len(flowEngChildren) {
		t.Fatalf("children %v", f.Children)
	}
	for i, c := range flowEngChildren {
		if got := f.Children[i].(forkFlowChild); got != (forkFlowChild{c.key, flowEngStory, c.state, c.rounds}) {
			t.Errorf("child %d: %+v", i, got)
		}
	}
}

// test_the_task_page_draws_the_same_workflow_as_the_goal
func TestForkFlowEngineTaskAndGoalDrawTheSameWorkflow(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowMedium, WorkflowCIGitHub, WorkflowStateVersion)
	g, tk := flowEngGoalOf(t, s), flowTaskOf(t, s, flowEngKey)
	for _, p := range [][2]any{{g.Workflow, tk.Workflow}, {g.Children, tk.Children}, {g.Layout, tk.Layout}, {flowEngIDs(g), flowEngIDs(tk)}} {
		a, _ := json.Marshal(p[0])
		b, _ := json.Marshal(p[1])
		if string(a) != string(b) {
			t.Errorf("goal %s, task %s", a, b)
		}
	}
}

// test_every_drawn_box_and_arrow_has_a_place (TestForkFlowLayoutNoOverlap checks that none overlap)
func TestForkFlowEngineEveryBoxAndArrowHasAPlace(t *testing.T) {
	for _, k := range ForkFlowEngineKinds {
		for _, c := range ForkFlowEngineCI {
			d := forkFlowDef(ForkFlowEngineKey(k, c))
			if d == nil || d.Kind == ForkFlowKindRunner {
				t.Fatalf("%s/%s not registered", k, c)
			}
			l := forkFlowGeometry(d)
			if len(l.Boxes) != len(d.Nodes) || len(l.Edges) != len(d.Edges) {
				t.Errorf("%s: %d of %d boxes, %d of %d arrows placed", d.Kind, len(l.Boxes), len(d.Nodes), len(l.Edges), len(d.Edges))
			}
			has := func(id string) bool {
				return slices.ContainsFunc(d.Nodes, func(n ForkFlowNode) bool { return n.ID == id })
			}
			if has(FlowNodeTests) != (c == WorkflowCILocal) || has(FlowNodeBranchQA) != (k == WorkflowHuge) {
				t.Errorf("%s: tests box %v, branch QA %v", d.Kind, has(FlowNodeTests), has(FlowNodeBranchQA))
			}
			seen := map[forkFlowXY]string{}
			for id, b := range l.Boxes {
				if o, dup := seen[b]; dup {
					t.Errorf("%s: %s and %s on one place", d.Kind, id, o)
				}
				seen[b] = id
			}
		}
	}
}

// test_workflow_db_is_never_written
func TestForkFlowEngineNeverWritesWorkflowDB(t *testing.T) {
	r, s := flowEngine(t)
	path := flowEngSeed(t, r, WorkflowHuge, WorkflowCINone, WorkflowStateVersion,
		flowEngIncident{"", WorkflowKindWarning, "land-refused", "checkout dirty"})
	snap := func() string {
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(path)
		names, _ := os.ReadDir(filepath.Dir(path))
		var ls []string
		for _, n := range names {
			ls = append(ls, n.Name())
		}
		return fmt.Sprintf("%x %d %v", b, st.ModTime().UnixNano(), ls)
	}
	before := snap()
	flowEngGoalOf(t, s)
	flowTaskOf(t, s, flowEngKey)
	if snap() != before {
		t.Fatal("workflow.db or its folder changed")
	}
}

// test_incidents_are_timeline_marks_with_their_reason
func TestForkFlowEngineIncidentsAreMarksWithTheirReason(t *testing.T) {
	r, s := flowEngine(t)
	flowEngSeed(t, r, WorkflowSimple, WorkflowCILocal, WorkflowStateVersion,
		flowEngIncident{"HM-3", WorkflowKindRejection, WorkflowCauseLocalTestsFailed, "2 tests failed: test_a, test_b"},
		flowEngIncident{"", WorkflowKindWarning, "land-refused", "the checkout has uncommitted changes"})
	f := flowEngGoalOf(t, s)
	var marks []forkFlowEvent
	for _, e := range f.Events {
		if e.Incident != nil {
			marks = append(marks, e)
		}
	}
	type mark struct{ lane, sev, cause, summary, table string }
	want := []mark{{FlowNodeChildReview, FlowSevBad, WorkflowCauseLocalTestsFailed, "2 tests failed: test_a, test_b", flowTableIncidents},
		{FlowNodeEngine, FlowSevWarn, "land-refused", "the checkout has uncommitted changes", flowTableIncidents}}
	var got []mark
	for _, e := range marks {
		got = append(got, mark{*e.Lane, e.Severity, e.Incident.Cause, e.Incident.Summary, e.Ref.Table})
	}
	if !slices.Equal(got, want) {
		t.Fatalf("marks %+v, want %+v", got, want)
	}
	if marks[0].ID != flowKeyIncident+"1" || marks[1].ID != flowKeyIncident+"2" {
		t.Errorf("incident keys %s %s, want W1 W2", marks[0].ID, marks[1].ID)
	}
	if n := flowNode(f, FlowNodeTests); n.State != FlowStateFail {
		t.Errorf("tests box %s, want fail", n.State)
	}
}

// test_the_old_workflow_has_no_incident_marks
func TestForkFlowEngineRunnerDiagramHasNoIncidentMarks(t *testing.T) {
	_, s := flowFixture(t)
	for _, e := range flowTaskOf(t, s, flowTestRunning).Events {
		if e.Incident != nil {
			t.Fatalf("incident mark on the runner diagram: %+v", e)
		}
	}
}

// test_a_hand_merge_is_an_amber_mark_not_a_judge_merge (main HM-65, owner decision F5)
func TestForkFlowHandMergeIsAnAmberMarkNotAJudgeMerge(t *testing.T) {
	r, _ := testRunner(t, "")
	emptyObsTranscripts(t, r)
	r.Log.Machine = "box-a"
	pr := map[string]any{"pr": "https://github.com/example/demo/pull/12"}
	writeEvents(t, r.Log.Path,
		ev(flowEngAt(60), flowEvDispatched, "T-5", "G-5", "www", "", "", nil),
		ev(flowEngAt(59), flowEvStarted, "T-5", "G-5", "www", "s-5", flowRoleTask, nil),
		ev(flowEngAt(50), flowEvPassed, "T-5", "G-5", "www", "s-5", flowRoleTask, pr),
		ev(flowEngAt(40), forkHandMergeEvent, "T-5", "G-5", "www", "", "", map[string]any{forkHMKeyVerified: true, forkHMKeyWhy: "the merge commit is on main"}),
		ev(flowEngAt(40), flowEvMerged, "T-5", "G-5", "www", "", "", pr),
		ev(flowEngAt(39), flowEvEnded, "T-5", "G-5", "www", "s-5", flowRoleTask, nil))
	h, err := r.ObsHandler()
	if err != nil {
		t.Fatal(err)
	}
	s := h.(*obsServer)
	s.now = func() time.Time { return flowTestNow }
	f := flowTaskOf(t, s, "box-a/T-5")
	var marks []forkFlowEvent
	for _, e := range f.Events {
		if strings.Contains(e.Title, flowTitleHandMerge) {
			marks = append(marks, e)
		}
	}
	if len(marks) != 1 || marks[0].Edge != nil || marks[0].Severity != FlowSevWarn || *marks[0].FromNode != FlowNodeMerged {
		t.Fatalf("hand-merge marks %+v", marks)
	}
	if n := flowNode(f, FlowNodeMerged); n.Note == nil || *n.Note != flowNoteHandMerge || n.State != FlowStateDone {
		t.Errorf("merged box %+v", n)
	}
	if c := flowEdge(f, FlowEdgeMerge).Counts.Forward; c != 0 {
		t.Errorf("judge to merged: %d, want none for a hand merge", c)
	}
}

// HM-146: the Goal screen's story run card reads derived.story_run, present for a goal with an engine run only.
func TestForkStoryRunDerivedOnTheGoalPage(t *testing.T) {
	r, s := flowEngine(t)
	route := forkTwin("/goal?g=" + flowEngGoal)
	if env := forkEnvelope(t, forkDo(t, s, http.MethodGet, route)); forkDig(env, "derived", forkDerivedStoryRun) != nil {
		t.Fatalf("story_run without workflow.db: %v", forkDig(env, "derived", forkDerivedStoryRun))
	}
	flowEngSeed(t, r, WorkflowSimple, WorkflowCILocal, WorkflowStateVersion,
		flowEngIncident{"HM-3", WorkflowKindRejection, "changes-requested", "before the resume"},
		flowEngIncident{"", WorkflowKindEscalation, WorkflowCauseOwnerResumed, "resumed"},
		flowEngIncident{"", WorkflowKindWarning, "land-refused", "after the resume"})
	got, _ := json.Marshal(forkDig(forkEnvelope(t, forkDo(t, s, http.MethodGet, route)), "derived", forkDerivedStoryRun))
	want, _ := json.Marshal(forkStoryRunView{Story: flowEngStory, Workflow: WorkflowSimple, CI: WorkflowCILocal,
		CIText: ForkFlowCIText[WorkflowCILocal], State: WorkflowRunBuilding, Children: 2, Reviewed: 1, Incidents: 1})
	var g, w map[string]any
	_, _ = json.Unmarshal(got, &g), json.Unmarshal(want, &w)
	if fmt.Sprint(g) != fmt.Sprint(w) {
		t.Fatalf("story_run %s, want %s", got, want)
	}
}

// A goal with two tasks folds the run's incidents once (found in the HM-146 browser check: they came once per task).
func TestForkFlowEngineGoalShowsEachIncidentOnce(t *testing.T) {
	r, s := flowEngine(t)
	writeEvents(t, r.Log.Path, ev(flowEngAt(10), flowEvDispatched, "T-91", flowEngGoal, "www", "", "", nil))
	flowEngSeed(t, r, WorkflowSimple, WorkflowCILocal, WorkflowStateVersion,
		flowEngIncident{"", WorkflowKindWarning, "land-refused", "the checkout has uncommitted changes"})
	var ids []string
	for _, e := range flowEngGoalOf(t, s).Events {
		if e.Incident != nil {
			ids = append(ids, e.ID)
		}
	}
	if !slices.Equal(ids, []string{flowKeyIncident + "1"}) {
		t.Fatalf("incident marks %v, want one W1", ids)
	}
}
