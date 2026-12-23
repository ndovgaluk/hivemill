package hm

// HM-145: the names of the story-run engine's workflow.db that the flow page reads. The engine (go/internal/workflow)
// imports package hm, so the shared values live here and the engine's own constants are defined from them; hm never
// imports the engine. The flow opens the file read-only and never creates or migrates it (fork_flow_engine.go).
const (
	WorkflowStateFile    = "workflow.db"
	WorkflowStateVersion = 3 // PRAGMA user_version; any other is read as unreadable
	WorkflowEventEntity  = "workflow"

	WorkflowSimple = "simple"
	WorkflowMedium = "medium"
	WorkflowHuge   = "huge"

	WorkflowEventChosen = "workflow-chosen" // chosen from size and complexity
	WorkflowEventGiven  = "workflow-given"  // named with --workflow

	WorkflowRunStarting   = "starting"
	WorkflowRunBuilding   = "building"
	WorkflowRunBlocked    = "blocked"
	WorkflowRunBuilt      = "built"
	WorkflowRunFailed     = "failed"
	WorkflowRunMerging    = "merging"
	WorkflowRunGating     = "gating"
	WorkflowRunLanding    = "landing"
	WorkflowRunLinking    = "linking"
	WorkflowRunReporting  = "reporting"
	WorkflowRunClosing    = "closing"
	WorkflowRunAnnouncing = "announcing"
	WorkflowRunDone       = "done"
	WorkflowRunCancelled  = "cancelled"

	WorkflowChildReviewed = "reviewed"
	WorkflowChildFixing   = "fixing"
	WorkflowChildStuck    = "stuck"
	WorkflowChildBlocked  = "blocked"
	WorkflowChildReported = "reported"
	WorkflowChildDone     = "done"

	WorkflowKindRejection  = "rejection"
	WorkflowKindFailure    = "failure"
	WorkflowKindWarning    = "warning"
	WorkflowKindEscalation = "escalation"

	WorkflowCauseLocalTestsFailed = "local-tests-failed"
	WorkflowCauseOwnerResumed     = "owner-resumed" // hivemill-workflow resume: incidents before it are dealt with
)

// WorkflowSchema is workflow.db at WorkflowStateVersion: the engine creates it (go/internal/workflow OpenState); the
// flow only reads it.
const WorkflowSchema = `
CREATE TABLE runs(goal_id TEXT PRIMARY KEY, story_key TEXT NOT NULL, workflow TEXT NOT NULL, task_id TEXT,
  state TEXT NOT NULL, created TEXT NOT NULL, updated TEXT NOT NULL, ci TEXT NOT NULL DEFAULT 'github', builder TEXT,
  builder_sid TEXT);
CREATE TABLE run_stories(goal_id TEXT NOT NULL, story_key TEXT NOT NULL, position INTEGER NOT NULL,
  PRIMARY KEY(goal_id, story_key));
CREATE TABLE children(goal_id TEXT NOT NULL, story_key TEXT NOT NULL, child_key TEXT NOT NULL, position INTEGER NOT NULL,
  state TEXT NOT NULL, rounds INTEGER NOT NULL DEFAULT 0, base_sha TEXT, head_sha TEXT, updated TEXT NOT NULL,
  reviewer TEXT, reviewer_sid TEXT, PRIMARY KEY(goal_id, child_key));
CREATE TABLE incidents(id INTEGER PRIMARY KEY AUTOINCREMENT, goal_id TEXT NOT NULL, child_key TEXT, kind TEXT NOT NULL,
  cause TEXT NOT NULL, actor TEXT NOT NULL, round INTEGER, base_sha TEXT, head_sha TEXT, summary TEXT NOT NULL,
  detail TEXT NOT NULL, created TEXT NOT NULL);
CREATE TABLE child_commits(goal_id TEXT NOT NULL, child_key TEXT NOT NULL, sha TEXT NOT NULL, subject TEXT NOT NULL,
  round INTEGER NOT NULL, position INTEGER NOT NULL, PRIMARY KEY(goal_id, child_key, sha));
CREATE TABLE pending(id INTEGER PRIMARY KEY AUTOINCREMENT, goal_id TEXT NOT NULL, child_key TEXT, action TEXT NOT NULL,
  payload TEXT NOT NULL, created TEXT NOT NULL);
CREATE TABLE counters(goal_id TEXT NOT NULL, name TEXT NOT NULL, value INTEGER NOT NULL, PRIMARY KEY(goal_id, name));
`
